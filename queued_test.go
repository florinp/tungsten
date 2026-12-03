package tungsten_test

import (
	"context"
	"encoding/csv"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

// readCSV parses a downloaded CSV file.
func readCSV(t *testing.T, body string) [][]string {
	t.Helper()

	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatalf("the download is no CSV: %v\n%s", err, body)
	}

	return rows
}

func seedCategories(t *testing.T, client *laraveltest.Client, names ...string) {
	t.Helper()

	for _, name := range names {
		client.Create(testapp.Categories, func(c *testapp.Category) { c.Name, c.Slug = name, strings.ToLower(name) })
	}
}

func TestTheBellListsOnlyTheSignedInUsersNotifications(t *testing.T) {
	client := newClient(t)
	admin := client.Create(testapp.Users, testapp.Admin)
	other := client.Create(testapp.Users, testapp.Admin)
	ctx := client.Context()
	mine := notify.Route{User: fmt.Sprint(admin.ID), Panel: "admin"}
	for _, n := range []notify.Notification{notify.Success("First"), notify.Info("Second").Body("More")} {
		if err := notify.SendTo(ctx, mine, n); err != nil {
			t.Fatal(err)
		}
	}
	// One for every panel, one for another panel, one for another user.
	if err := notify.SendTo(ctx, notify.Route{User: fmt.Sprint(admin.ID)}, notify.Warning("Everywhere")); err != nil {
		t.Fatal(err)
	}
	if err := notify.SendTo(ctx, notify.Route{User: fmt.Sprint(admin.ID), Panel: "elsewhere"}, notify.Warning("Other panel")); err != nil {
		t.Fatal(err)
	}
	if err := notify.SendTo(ctx, notify.Route{User: fmt.Sprint(other.ID), Panel: "admin"}, notify.Danger("Not yours")); err != nil {
		t.Fatal(err)
	}

	p := tungstentest.Panel(t, client, "admin").ActingAs(&admin)
	shared := p.Shared()
	if shared.Notifications == nil || shared.Notifications.URL != "/admin/-/notifications" || shared.Notifications.PollSeconds != 30 {
		t.Errorf("the bell's config is %+v, want the list URL and 30s polling", shared.Notifications)
	}
	if unread := p.Visit("").Prop[int]("tungsten.unread"); unread != 3 {
		t.Errorf("the unread prop is %d, want 3", unread)
	}

	list := p.Notifications()
	titles := []string{}
	for _, n := range list.Items {
		titles = append(titles, n.Title)
	}
	if !slices.Equal(titles, []string{"Everywhere", "Second", "First"}) {
		t.Fatalf("the bell lists %q, want the user's own, newest first", titles)
	}
	if list.Unread != 3 || list.Items[1].Body != "More" {
		t.Errorf("the list is %+v", list)
	}

	// Another user's notification can't be read or deleted: it answers
	// as one that doesn't exist.
	theirs := tungstentest.Panel(t, client, "admin").ActingAs(&other).DatabaseNotification("Not yours")
	if res := p.MarkNotificationRead(theirs.ID); res.Status != http.StatusNotFound {
		t.Errorf("marking another user's notification read answered %d, want 404", res.Status)
	}
	if res := p.DeleteNotification(theirs.ID); res.Status != http.StatusNotFound {
		t.Errorf("deleting another user's notification answered %d, want 404", res.Status)
	}
	tungstentest.Panel(t, client, "admin").ActingAs(&other).AssertDatabaseNotified("Not yours").AssertUnreadNotifications(1)

	if res := p.MarkNotificationRead(list.Items[2].ID); res.Status != http.StatusOK {
		t.Fatalf("marking read answered %d: %s", res.Status, res.Body)
	}
	p.AssertUnreadNotifications(2)
	if res := p.DeleteNotification(list.Items[1].ID); res.Status != http.StatusOK {
		t.Fatalf("deleting answered %d: %s", res.Status, res.Body)
	}
	p.AssertNotDatabaseNotified("Second").AssertUnreadNotifications(1)
	if res := p.MarkAllNotificationsRead(); res.Status != http.StatusOK {
		t.Fatalf("marking all read answered %d: %s", res.Status, res.Body)
	}
	p.AssertUnreadNotifications(0)
	tungstentest.Panel(t, client, "admin").ActingAs(&other).AssertUnreadNotifications(1)
}

func TestTheBellNeedsASignedInUserThePanelLetsIn(t *testing.T) {
	client := newClient(t)
	if res := tungstentest.Panel(t, client, "admin").Fetch(http.MethodGet, "/admin/-/notifications"); res.Status != http.StatusUnauthorized {
		t.Errorf("a guest's list answered %d, want 401", res.Status)
	}
	user := client.Create(testapp.Users)
	if res := tungstentest.Panel(t, client, "admin").ActingAs(&user).Fetch(http.MethodGet, "/admin/-/notifications"); res.Status != http.StatusForbidden {
		t.Errorf("a refused user's list answered %d, want 403", res.Status)
	}
}

func TestNotificationsPageBackwards(t *testing.T) {
	client := newClient(t)
	admin := client.Create(testapp.Users, testapp.Admin)
	for i := range 25 {
		if err := notify.SendTo(client.Context(), notify.Route{User: fmt.Sprint(admin.ID), Panel: "admin"}, notify.Info(lang.Text(fmt.Sprintf("N%02d", i)))); err != nil {
			t.Fatal(err)
		}
	}
	p := tungstentest.Panel(t, client, "admin").ActingAs(&admin)
	first := p.Notifications()
	if len(first.Items) != 20 || first.Items[0].Title != "N24" || first.Next == "" {
		t.Fatalf("the first page has %d items from %q, next %q", len(first.Items), first.Items[0].Title, first.Next)
	}
	res := p.NotificationsResponse(first.Next)
	var second wire.NotificationList
	if err := json.Unmarshal([]byte(res.Body), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 5 || second.Items[0].Title != "N04" || second.Next != "" {
		t.Errorf("the second page has %d items from %q, next %q", len(second.Items), second.Items[0].Title, second.Next)
	}
}

func TestExportWritesTheTablesQueryToACSVAndNotifies(t *testing.T) {
	client := newUploadClient(t)
	seedCategories(t, client, "Cherry", "Apple", "Banana", "Apricot", "Avocado", "Date", "Almond")
	admin := adminPanel(t, client)

	// The export runs on the table's search and sort, in chunks of 3.
	list := admin.List("categories").Search("a").SortBy("-name")
	list.MountAction("export").
		AssertActionData(tungstentest.State{"columns": []any{"name", "slug"}}).
		SetActionData(tungstentest.State{"columns": []any{"name"}}).
		CallAction().
		AssertNotified("Started").
		AssertOutcome(wire.OutcomeSuccess)

	n := admin.DatabaseNotification("Export completed")
	if n.Status != wire.StatusSuccess || !strings.Contains(n.Body, "Exported 6 rows") {
		t.Errorf("the notification is %+v", n)
	}
	res := admin.Download(n, "Download")
	if res.Status != http.StatusOK {
		t.Fatalf("the download answered %d: %s", res.Status, res.Body)
	}
	if got := res.Header.Get("Content-Disposition"); !strings.Contains(got, ".csv") {
		t.Errorf("the download is named %q, want a .csv file", got)
	}
	rows := readCSV(t, res.Body)
	want := [][]string{{"Name"}, {"Date"}, {"Banana"}, {"Avocado"}, {"Apricot"}, {"Apple"}, {"Almond"}}
	if fmt.Sprint(rows) != fmt.Sprint(want) {
		t.Errorf("the CSV is %q, want %q", rows, want)
	}

	// The batch had a job per chunk, and the part files are gone.
	batch, err := db.Table("job_batches").First[struct{ TotalJobs, FailedJobs int }](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if batch.TotalJobs != 2 || batch.FailedJobs != 0 {
		t.Errorf("the batch ran %d jobs with %d failures, want 2 and 0", batch.TotalJobs, batch.FailedJobs)
	}
	run, err := db.Table(runs.Table).First[runs.Run](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != runs.Completed || run.Processed != 6 || run.Total != 6 {
		t.Errorf("the run is %+v", run)
	}
	for _, part := range runs.Parts(run.ID, 2) {
		client.Disk("local").AssertMissing(part)
	}
}

func TestAnExportsDownloadIsOnlyForTheUserWhoStartedIt(t *testing.T) {
	client := newUploadClient(t)
	seedCategories(t, client, "Apple")
	admin := adminPanel(t, client)
	admin.List("categories").MountAction("export").CallAction()
	n := admin.DatabaseNotification("Export completed")
	url := n.Actions[0].URL

	otherAdmin := client.Create(testapp.Users, testapp.Admin)
	if res := tungstentest.Panel(t, client, "admin").ActingAs(&otherAdmin).Fetch(http.MethodGet, url); res.Status != http.StatusNotFound {
		t.Errorf("another admin's download answered %d, want 404", res.Status)
	}
	if res := tungstentest.Panel(t, client, "admin").Fetch(http.MethodGet, url); res.Status != http.StatusUnauthorized {
		t.Errorf("a guest's download answered %d, want 401", res.Status)
	}
	if res := admin.Fetch(http.MethodGet, "/admin/-/imports/"+strings.TrimSuffix(strings.TrimPrefix(url, "/admin/-/exports/"), "/download")+"/failed-rows"); res.Status != http.StatusNotFound {
		t.Errorf("an export's file under the imports URL answered %d, want 404", res.Status)
	}
	if res := admin.Fetch(http.MethodGet, url); res.Status != http.StatusOK {
		t.Errorf("the user's own download answered %d, want 200", res.Status)
	}
}

func TestABulkExportWritesTheSelectionWithItsOwnColumns(t *testing.T) {
	client := newUploadClient(t)
	seedCategories(t, client, "Apple", "Banana", "Cherry")
	cats, err := model.Query[testapp.Category]().OrderBy("name").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	admin := adminPanel(t, client)
	admin.List("categories").Select(cats[0], cats[2]).MountAction("table.main.bulk.export").
		AssertActionData(tungstentest.State{"columns": []any{"name", "shout"}}).
		CallAction().AssertNotified("Started")

	rows := readCSV(t, admin.Download(admin.DatabaseNotification("Export completed"), "Download").Body)
	want := [][]string{{"Name", "Shout"}, {"Apple", "APPLE"}, {"Cherry", "CHERRY"}}
	if fmt.Sprint(rows) != fmt.Sprint(want) {
		t.Errorf("the CSV is %q, want %q", rows, want)
	}
}

func TestExportsEscapeFormulas(t *testing.T) {
	client := newUploadClient(t)
	seedCategories(t, client, "=HYPERLINK(\"x\")")
	admin := adminPanel(t, client)
	admin.List("categories").MountAction("export").CallAction()
	rows := readCSV(t, admin.Download(admin.DatabaseNotification("Export completed"), "Download").Body)
	if rows[1][0] != "'=HYPERLINK(\"x\")" {
		t.Errorf("the cell is %q, want the formula escaped", rows[1][0])
	}
}

// TestAnExportOf100kRowsRunsInBatches is M9's acceptance test: 100,000
// rows export through a batch of jobs that each write one chunk, the
// parts are joined by streaming, and the user is notified. The heap stays
// far below the size of the rows.
func TestAnExportOf100kRowsRunsInBatches(t *testing.T) {
	if testing.Short() {
		t.Skip("seeds 100,000 rows")
	}
	const total = 100_000
	client := laraveltest.New(t, testapp.OptionsWith(testapp.NewExportPanel()),
		laraveltest.Env(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        "base64:dHVuZ3N0ZW4tdGVzdC1rZXktMzItYnl0ZXMtbG9uZyE=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
			"BCRYPT_ROUNDS":  "4",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.FakeDisk("local", "public"),
	)
	ctx := client.Context()
	now := time.Now().UTC()
	batch := make([]db.Values, 0, 500)
	for i := range total {
		batch = append(batch, db.Values{"name": fmt.Sprintf("Category %06d", i), "slug": fmt.Sprintf("category-%06d", i), "description": "", "created_at": now, "updated_at": now})
		if len(batch) == cap(batch) {
			if err := db.Table("categories").Insert(ctx, batch...); err != nil {
				t.Fatal(err)
			}
			batch = batch[:0]
		}
	}
	admin := adminPanel(t, client)

	list := admin.List("categories")
	a := list.MountAction("export")
	peak := watchHeap(t)
	a.CallAction().AssertNotified("Started")
	growth := peak()
	t.Logf("the heap grew by at most %d MiB during the export", growth>>20)
	if growth > 32<<20 {
		t.Errorf("the heap grew by %d MiB during the export: the rows are held in memory", growth>>20)
	}

	n := admin.DatabaseNotification("Export completed")
	if !strings.Contains(n.Body, "Exported 100000 rows") {
		t.Errorf("the notification says %q", n.Body)
	}
	jobs, err := db.Table("job_batches").First[struct{ TotalJobs, PendingJobs, FailedJobs int }](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if jobs.TotalJobs != total/1000 || jobs.PendingJobs != 0 || jobs.FailedJobs != 0 {
		t.Errorf("the batch is %+v, want %d jobs, all done", jobs, total/1000)
	}
	res := admin.Download(n, "Download")
	if res.Status != http.StatusOK {
		t.Fatalf("the download answered %d", res.Status)
	}
	rows := readCSV(t, res.Body)
	if len(rows) != total+1 || rows[1][0] != "Category 000000" || rows[total][0] != "Category 099999" {
		t.Errorf("the CSV has %d lines, from %q to %q", len(rows), rows[1], rows[len(rows)-1])
	}
}

// watchHeap samples the live heap until the returned function is called,
// which returns how far it grew above where it started.
func watchHeap(t *testing.T) func() uint64 {
	t.Helper()

	old := debug.SetGCPercent(10)
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	base := stats.HeapAlloc
	var top atomic.Uint64
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		var s runtime.MemStats
		for ctx.Err() == nil {
			runtime.ReadMemStats(&s)
			if s.HeapAlloc > top.Load() {
				top.Store(s.HeapAlloc)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	return func() uint64 {
		stop()
		<-done
		debug.SetGCPercent(old)
		if top.Load() < base {
			return 0
		}
		return top.Load() - base
	}
}

func TestAnImportReportsItsFailedRows(t *testing.T) {
	client := newUploadClient(t)
	seedCategories(t, client, "Existing")
	admin := adminPanel(t, client)

	file := "Title,Slug,Notes\n" +
		"Apple,apple,first\n" +
		",no-name,missing name\n" +
		"Banana,banana,\n" +
		"Existing,dup,already there\n" +
		"Cherry,cherry,\n" +
		"Banana,banana-2,duplicate in the file\n" +
		"Date,,no slug\n"
	a := admin.List("categories").MountAction("import").
		Upload("file", tungstentest.NewFile("categories.csv", []byte(file)))
	// The mapping is guessed from the header: "Title" matches no column,
	// "Slug" matches slug.
	a.AssertActionData(tungstentest.State{"column_slug": "Slug"})
	a.SetActionData(tungstentest.State{"column_name": "Title"}).
		CallAction().
		AssertHasNoActionErrors().
		AssertNotified("Started")

	names := []string{}
	cats, err := model.Query[testapp.Category]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		names = append(names, c.Name)
	}
	if !slices.Equal(names, []string{"Existing", "Apple", "Banana", "Cherry"}) {
		t.Errorf("the categories are %q, want the valid rows imported", names)
	}

	n := admin.DatabaseNotification("Import completed with errors")
	if n.Status != wire.StatusWarning || !strings.Contains(n.Body, "Imported 3 of 7 rows. 4 rows failed.") {
		t.Errorf("the notification is %+v", n)
	}
	res := admin.Download(n, "Download failed rows")
	if res.Status != http.StatusOK {
		t.Fatalf("the failed rows answered %d: %s", res.Status, res.Body)
	}
	rows := readCSV(t, res.Body)
	if len(rows) != 5 || !slices.Equal(rows[0], []string{"Title", "Slug", "Notes", "Error"}) {
		t.Fatalf("the failed rows are %q", rows)
	}
	failed := []string{}
	for _, r := range rows[1:] {
		failed = append(failed, r[0]+"|"+r[1])
		if r[3] == "" {
			t.Errorf("the failed row %q has no error", r)
		}
	}
	if !slices.Equal(failed, []string{"|no-name", "Existing|dup", "Banana|banana-2", "Date|"}) {
		t.Errorf("the failed rows are %q", failed)
	}
	if !strings.Contains(rows[1][3], "Name field is required") {
		t.Errorf("the error of a row without a name is %q", rows[1][3])
	}

	// Only the user who imported may download the failed rows, and the
	// uploaded file is gone.
	other := client.Create(testapp.Users, testapp.Admin)
	if res := tungstentest.Panel(t, client, "admin").ActingAs(&other).Fetch(http.MethodGet, n.Actions[0].URL); res.Status != http.StatusNotFound {
		t.Errorf("another admin's download answered %d, want 404", res.Status)
	}
	var left []string
	for p, err := range client.Disk("local").AllFiles(client.Context(), "tungsten-imports") {
		if err != nil {
			t.Fatal(err)
		}
		left = append(left, p)
	}
	if len(left) != 0 {
		t.Errorf("the uploaded files %q are left", left)
	}
}

func TestAnImportWithoutErrorsNotifiesSuccess(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)
	admin.List("categories").MountAction("import").
		Upload("file", tungstentest.NewFile("c.csv", []byte("name,slug\nFig,fig\nGrape,grape\n"))).
		AssertActionData(tungstentest.State{"column_name": "name", "column_slug": "slug"}).
		CallAction().AssertNotified("Started")

	n := admin.DatabaseNotification("Import completed")
	if !strings.Contains(n.Body, "Imported 2 rows") || len(n.Actions) != 0 {
		t.Errorf("the notification is %+v", n)
	}
}

func TestAnEmptyImportFileKeepsTheModalOpen(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)
	admin.List("categories").MountAction("import").
		Upload("file", tungstentest.NewFile("c.csv", []byte("name,slug\n"))).
		CallAction().
		AssertNotified("Nothing to import").
		AssertOutcome(wire.OutcomeFailed)
	if n, err := db.Table(runs.Table).Count(client.Context()); err != nil || n != 0 {
		t.Errorf("%d runs were started, want none (%v)", n, err)
	}
}

func TestAQueuedBulkActionRunsInKeyOrderChunks(t *testing.T) {
	client := newClient(t)
	seedCategories(t, client, "A", "B", "C", "D", "E", "F", "G")
	cats, err := model.Query[testapp.Category]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	admin := adminPanel(t, client)
	admin.List("categories").SelectAllMatching().Deselect(cats[1]).CallBulkAction("describe")

	described, err := model.Query[testapp.Category]().WhereEq("description", "described").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if described != 6 {
		t.Errorf("%d categories were described, want 6", described)
	}
	admin.AssertDatabaseNotified("Done")
	// The batch started with one job, which added the others.
	batch, err := db.Table("job_batches").First[struct{ TotalJobs int }](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if batch.TotalJobs != 3 {
		t.Errorf("the batch ran %d jobs, want 3 chunks of 3", batch.TotalJobs)
	}
}

func TestAQueuedRunIsAuthorizedAgainInItsJobs(t *testing.T) {
	client := newUploadClient(t)
	seedCategories(t, client, "Apple")
	admin := client.Create(testapp.Users, testapp.Admin)
	p := tungstentest.Panel(t, client, "admin").ActingAs(&admin)
	ctx := client.Context()

	// A run whose user is no longer an admin fails in its job, and says so.
	run, err := runs.Create(ctx, runs.Run{Kind: runs.KindExport, UserID: fmt.Sprint(admin.ID), Panel: "admin", Resource: "categories", Action: "table.main.header.export"},
		runs.Payload{Selection: &wire.Selection{All: true}, Chunk: 10, Parts: 1, Columns: []string{"name"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &admin, db.Values{"is_admin": false}); err != nil {
		t.Fatal(err)
	}
	_ = runs.Dispatch(ctx, run, 1)
	if err := model.Update(ctx, &admin, db.Values{"is_admin": true}); err != nil {
		t.Fatal(err)
	}
	p.AssertDatabaseNotified("The action failed").AssertNotDatabaseNotified("Export completed")
	run, err = runs.Find(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != runs.Failed || run.File != "" {
		t.Errorf("the run is %+v, want failed without a file", run)
	}

	// A run naming an action the table doesn't have fails the same way.
	forged, err := runs.Create(ctx, runs.Run{Kind: runs.KindExport, UserID: fmt.Sprint(admin.ID), Panel: "admin", Resource: "categories", Action: "table.main.header.nope"},
		runs.Payload{Selection: &wire.Selection{All: true}, Chunk: 10, Parts: 1})
	if err != nil {
		t.Fatal(err)
	}
	_ = runs.Dispatch(ctx, forged, 1)
	if forged, _ = runs.Find(ctx, forged.ID); forged.Status != runs.Failed {
		t.Errorf("the forged run is %q, want failed", forged.Status)
	}
}

func TestAPanelWithQueuedActionsNeedsDatabaseNotifications(t *testing.T) {
	p := testapp.Panel()
	p2 := testapp.PanelWithoutNotifications()
	if err := p.Check(); err != nil {
		t.Fatal(err)
	}
	err := p2.Check()
	if err == nil || !strings.Contains(err.Error(), "call DatabaseNotifications()") {
		t.Errorf("Check says %v, want it to ask for DatabaseNotifications", err)
	}
}
