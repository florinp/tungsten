package feature_test

import (
	"encoding/csv"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheNotifyMeActionLandsBehindTheBell(t *testing.T) {
	client := tests.New(t)
	a := admin(t, client)
	if a.Shared().Notifications == nil {
		t.Fatal("the admin panel shows no bell")
	}

	a.List("posts").MountAction("notify_me").CallAction().AssertNotified("Notification sent")
	n := a.DatabaseNotification("Hello from the blog")
	if n.Body != "Database notifications show up behind the bell." || n.ReadAt != "" {
		t.Errorf("the notification is %+v", n)
	}
	a.AssertUnreadNotifications(1)
	if res := a.MarkNotificationRead(n.ID); res.Status != http.StatusOK {
		t.Fatalf("marking read answered %d", res.Status)
	}
	a.AssertUnreadNotifications(0)
}

func TestExportingPostsDownloadsACSV(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Apple pie" })
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Banana bread" })
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Cherry tart" })
	a := admin(t, client)

	a.List("posts").Search("an").MountAction("table.main.header.export").
		SetActionData(tungstentest.State{"columns": []any{"title", "status"}}).
		CallAction().AssertNotified("Started")

	res := a.Download(a.DatabaseNotification("Export completed"), "Download")
	if res.Status != http.StatusOK {
		t.Fatalf("the download answered %d", res.Status)
	}
	rows, err := csv.NewReader(strings.NewReader(res.Body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][0] != "Title" || rows[1][0] != "Banana bread" || rows[1][1] != "Draft" {
		t.Errorf("the CSV is %q", rows)
	}
}

func TestImportingPostsReportsFailedRows(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	a := admin(t, client)
	file := "title,slug,status,body\n" +
		"Imported,imported,draft,Hello\n" +
		"Bad slug,Not A Slug,draft,\n" +
		"Unknown status,unknown-status,archived,\n"

	a.List("posts").MountAction("import").
		Upload("file", tungstentest.NewFile("posts.csv", []byte(file))).
		AssertActionData(tungstentest.State{"column_title": "title", "column_slug": "slug", "column_status": "status", "column_body": "body"}).
		CallAction().AssertNotified("Started")

	if n, err := model.Query[models.Post]().Count(client.Context()); err != nil || n != 1 {
		t.Errorf("%d posts were imported, want 1 (%v)", n, err)
	}
	n := a.DatabaseNotification("Import completed with errors")
	if !strings.Contains(n.Body, "Imported 1 of 3 rows. 2 rows failed.") {
		t.Errorf("the notification says %q", n.Body)
	}
	res := a.Download(n, "Download failed rows")
	rows, err := csv.NewReader(strings.NewReader(res.Body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[1][0] != "Bad slug" || rows[2][0] != "Unknown status" {
		t.Errorf("the failed rows are %q", rows)
	}
}
