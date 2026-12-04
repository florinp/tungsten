package tungsten_test

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
)

// genApp copies testdata/genapp, a small app with a Post model and no
// admin package, to a temporary directory, as a module that uses this
// repository.
func genApp(t *testing.T) string {
	t.Helper()

	repo, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src := filepath.Join("testdata", "genapp")
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if rel == "go.mod.txt" {
			rel, data = "go.mod", []byte(strings.Replace(string(data), "REPO", repo, 1))
		}
		target := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	// The blog's go.sum covers every module the app needs.
	sum, err := os.ReadFile(filepath.Join("examples", "blog", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0o644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func generatorClient(t *testing.T, dir string, panels ...panel.Any) *laraveltest.Client {
	t.Helper()
	if len(panels) == 0 {
		panels = []panel.Any{panel.New[testapp.User]("admin")}
	}

	return laraveltest.New(t, testapp.OptionsWith(panels...), testEnv, laraveltest.RefreshDatabase,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
}

// goCmd runs the go command in dir.
func goCmd(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// TestTheGeneratedResourceCompilesAndPassesItsSmokeTest is M8's acceptance
// criterion: make:tungsten-resource Post writes a resource that compiles
// and passes the smoke test it writes. The other generators' files are
// compiled and booted with it.
func TestTheGeneratedResourceCompilesAndPassesItsSmokeTest(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and tests a generated app")
	}
	dir := genApp(t)
	client := generatorClient(t, dir)

	client.Command("make:tungsten-panel admin").AssertSuccessful().
		AssertErrorOutputContains("Created admin/admin_panel.go").
		AssertErrorOutputContains("tungsten.New(admin.AdminPanel())")
	// A panel with tenancy compiles too; the tags stand in for teams.
	client.Command("make:tungsten-panel workspace --tenant=Tag").AssertSuccessful().
		AssertErrorOutputContains("Created admin/workspace_panel.go")
	if src := read(t, dir, "admin/workspace_panel.go"); !strings.Contains(src, `tenancy.Config[models.User, models.Tag]`) || !strings.Contains(src, `db.Table("tag_user").Select("tag_id")`) {
		t.Errorf("admin/workspace_panel.go is\n%s", src)
	}
	client.Command("make:tungsten-resource Post --register --view").AssertSuccessful().
		AssertErrorOutputContains("Created admin/posts.go").
		AssertErrorOutputContains("Created tests/feature/posts_resource_test.go").
		AssertErrorOutputContains("Added the resource to admin/resources.go").
		AssertErrorOutputContains("Post has comments")
	// The smoke test signs in a user, so a resource over users starts with
	// one record, not none.
	client.Command("make:tungsten-resource User --register").AssertSuccessful().
		AssertErrorOutputContains("Created tests/feature/users_resource_test.go")
	client.Command("make:tungsten-page Settings --form").AssertSuccessful()
	client.Command("make:tungsten-page Reports --react").AssertSuccessful().
		AssertErrorOutputContains("Created resources/js/pages/admin/Reports.tsx")
	client.Command("make:tungsten-page About").AssertSuccessful()
	client.Command("make:tungsten-widget PostsOverview").AssertSuccessful()
	client.Command("make:tungsten-widget Signups --chart").AssertSuccessful()
	client.Command("make:tungsten-widget LatestPosts --table=Post").AssertSuccessful()
	client.Command("make:tungsten-widget Welcome --react").AssertSuccessful().
		AssertErrorOutputContains("'app.welcome': { kind: 'widget', component: Welcome },")

	posts := read(t, dir, "admin/posts.go")
	for _, want := range []string{
		`form.TextInput("title").MaxLength(255).Required()`,
		`form.Textarea("body").ColumnSpanFull().Required()`,
		`form.Select("status").Options(r.postStatusOptions()...).Required()`,
		`form.Select("author_id").Label("Author").Relationship("author", "name").Searchable()`,
		`form.Select("tags").Relationship("tags", "name").Multiple().Searchable()`,
		`t.Text("author.name").Label("Author")`,
		`t.TernaryFilter("featured")`,
		`{Value: string(models.PostDraft), Label: "Draft"}`,
		`entry.Badge("tags.name").Label("Tags")`,
	} {
		if !strings.Contains(posts, want) {
			t.Errorf("admin/posts.go lacks %s:\n%s", want, posts)
		}
	}
	if list := read(t, dir, "admin/resources.go"); !strings.Contains(list, "resource.New[models.Post](PostResource{}),") {
		t.Errorf("admin/resources.go is\n%s", list)
	}

	// Put the pages and widgets on the panel, so starting the app checks
	// them too.
	panelFile := filepath.Join(dir, "admin", "admin_panel.go")
	source := read(t, dir, "admin/admin_panel.go")
	source = strings.Replace(source, "Resources(Resources...)",
		"Resources(Resources...).Pages(SettingsPage(), ReportsPage(), AboutPage()).Dashboard(PostsOverviewWidget(), SignupsWidget(), LatestPostsWidget(), WelcomeWidget())", 1)
	if err := os.WriteFile(panelFile, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	goCmd(t, dir, "build", "./...")
	goCmd(t, dir, "vet", "./...")
	goCmd(t, dir, "test", "./...")
}

func TestGeneratorsNeverOverwriteWithoutForce(t *testing.T) {
	dir := genApp(t)
	client := generatorClient(t, dir)

	client.Command("make:tungsten-resource Post --no-test").AssertSuccessful().
		AssertErrorOutputContains(".Resources(resource.New[models.Post](admin.PostResource{}))")
	client.Command("make:tungsten-resource Post --no-test").AssertFailed().AssertErrorOutputContains("pass --force to replace it")
	client.Command("make:tungsten-resource Post --no-test --force --empty").AssertSuccessful()
	if posts := read(t, dir, "admin/posts.go"); !strings.Contains(posts, "// TODO: add fields") {
		t.Errorf("--force --empty didn't replace the file:\n%s", posts)
	}
	client.Command("make:tungsten-resource Missing").AssertExitCode(2).AssertErrorOutputContains("it has Comment, Post, Tag, User")
}

func TestRegisterAddsAResourceToTheListOnce(t *testing.T) {
	dir := genApp(t)
	client := generatorClient(t, dir)

	client.Command("make:tungsten-resource Tag --register --no-test").AssertSuccessful().
		AssertErrorOutputContains("Created admin/resources.go").
		AssertErrorOutputContains(".Resources(admin.Resources...)")
	client.Command("make:tungsten-resource Post --register --no-test").AssertSuccessful()
	client.Command("make:tungsten-resource Post --register --no-test --force").AssertSuccessful().
		AssertErrorOutputContains("lists the resource already")

	list := read(t, dir, "admin/resources.go")
	if strings.Count(list, "resource.New[models.Post](PostResource{})") != 1 || !strings.Contains(list, "resource.New[models.Tag](TagResource{})") {
		t.Errorf("admin/resources.go is\n%s", list)
	}
	if strings.Contains(read(t, dir, "bootstrap/app.go"), "PostResource") {
		t.Error("the generator edited bootstrap/app.go")
	}
}

func TestMakeUserCreatesAUserAndWarnsWhenTheGateRefuses(t *testing.T) {
	dir := t.TempDir()
	p := panel.New[testapp.User]("admin").Access(func(_ context.Context, u *testapp.User) error {
		if !u.IsAdmin {
			return auth.Deny("Only admins may sign in.")
		}
		return nil
	})
	client := generatorClient(t, dir, p)

	client.Command("make:tungsten-user",
		laraveltest.Answer("What is the user's name?", "Ada"),
		laraveltest.Answer("What is their email address?", "ada@example.com"),
		laraveltest.Answer("Choose a password", "correct-horse"),
	).AssertSuccessful().
		AssertErrorOutputContains("Created Ada <ada@example.com>.").
		AssertErrorOutputContains("The admin panel's Access gate refuses this user: Only admins may sign in.")
	client.AssertDatabaseHas("users", db.Values{"name": "Ada", "email": "ada@example.com"})

	client.Command("make:tungsten-user --name Bo --email bo@example.com --password short-pw --panel nope").AssertExitCode(2)
	client.Command("make:tungsten-user --name Bo --email bo@example.com --password long-enough").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"email": "bo@example.com"})
}
