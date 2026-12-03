package tungsten_test

import (
	"net/http"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func TestAModalFormIsFilledOnTheServerAndValidatedInItsOwnBag(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, post("Draft"))

	list := adminPanel(t, client).List("posts")
	modal := list.MountAction("change_status", post).
		AssertActionData(tungstentest.State{"status": "draft"})
	modal.SetActionData(tungstentest.State{"status": "published", "reason": "no"}).
		CallAction().
		AssertHasActionErrors("reason").
		AssertMounted(1)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "status": "draft"})

	modal.SetActionData(tungstentest.State{"reason": "Ready to go"}).
		CallAction().
		AssertHasNoActionErrors().
		AssertOutcome(wire.OutcomeSuccess).
		AssertNotified("Status changed").
		AssertMounted(0)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "status": "published"})
	// Published posts hide the action.
	adminPanel(t, client).List("posts").AssertActionHidden("change_status", post)
}

func TestModalErrorsNeverMarkThePageForm(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, post("Edited"))

	edit := adminPanel(t, client).Edit("posts", post)
	edit.MountAction("note").
		CallAction().
		AssertHasActionErrors("note").
		AssertPageErrors()

	// The page form's own errors stay in the default bag.
	edit.Fill(tungstentest.State{"title": ""}).Submit().AssertHasErrors("title")
}

func TestANestedActionReadsItsParentsData(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, post("Old title"))

	modal := adminPanel(t, client).List("posts").MountAction("revise", post).
		AssertActionData(tungstentest.State{"title": "Old title"}).
		AssertActionHidden("never").
		SetActionData(tungstentest.State{"title": "Unsaved title"}).
		MountAction("preview").
		AssertActionData(tungstentest.State{"heading": "UNSAVED TITLE"}).
		AssertMounted(2)
	if text := tungstentest.PropString(modal.Form().Form[0], "content"); text != "UNSAVED TITLE" {
		t.Errorf("the preview shows %q", text)
	}
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Old title"})
}

func TestANestedActionCanCloseItsParents(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, post("Old title"))

	adminPanel(t, client).List("posts").MountAction("revise", post).
		SetActionData(tungstentest.State{"title": "Published title"}).
		MountAction("publish_now").
		CallAction().
		AssertOutcome(wire.OutcomeSuccess).
		AssertMounted(0)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Published title", "status": "published"})
}

func TestHiddenActionsPostedDirectlyAreForbidden(t *testing.T) {
	client := newClient(t)
	published := client.Create(testapp.Posts, post("Live", status("published")))
	draft := client.Create(testapp.Posts, post("Draft"))
	admin := adminPanel(t, client)

	list := admin.List("posts")
	run := list.ActionRun("table.main.record.change_status", strconv.FormatInt(published.ID, 10))
	run.Data = map[string]any{"status": "draft", "reason": "Forged run"}
	list.RunAction(run).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseHas("posts", db.Values{"id": published.ID, "status": "published"})

	// A hidden footer action, under a visible parent.
	nested := list.ActionRun("table.main.record.revise/never", strconv.FormatInt(draft.ID, 10))
	nested.Stack = []wire.ActionFrame{{Action: "table.main.record.revise", Data: map[string]any{}}}
	list.RunAction(nested).AssertStatus(http.StatusForbidden)
	// A stack that skips its parent.
	skipped := list.ActionRun("table.main.record.revise/preview", strconv.FormatInt(draft.ID, 10))
	list.RunAction(skipped).AssertStatus(http.StatusForbidden)

	edit := admin.Edit("posts", draft).AssertActionHidden("never").AssertActionVisible("feature")
	if res := edit.RunAction(edit.ActionRun("page.never")); res.Status != http.StatusForbidden {
		t.Errorf("running a hidden page action answered %d", res.Status)
	}
	page := edit.PageProps()
	mount := admin.MountRequest(wire.MountRequest{
		PageRef:    wire.PageRef{Route: page.Route, PageKey: page.RecordKey, Signature: page.Signature},
		ActionCall: wire.ActionCall{Action: "page.never"},
	})
	if mount.Status != http.StatusForbidden {
		t.Errorf("mounting a hidden page action answered %d", mount.Status)
	}
}

func TestHaltCancelAndFailureRollBackAndKeepTheModalAsTheySay(t *testing.T) {
	client := newClient(t)
	p := client.Create(testapp.Posts, post("Original"))
	list := adminPanel(t, client).List("posts")

	list.MountAction("check", p).SetActionData(tungstentest.State{"code": "halt"}).CallAction().
		AssertOutcome(wire.OutcomeHalted).AssertNotified("Halted").AssertMounted(1)
	client.AssertDatabaseHas("posts", db.Values{"id": p.ID, "title": "Original"})

	list.MountAction("check", p).SetActionData(tungstentest.State{"code": "cancel"}).CallAction().
		AssertOutcome(wire.OutcomeCancelled).AssertMounted(0)
	client.AssertDatabaseHas("posts", db.Values{"id": p.ID, "title": "Original"})

	list.MountAction("check", p).SetActionData(tungstentest.State{"code": "fail"}).CallAction().
		AssertOutcome(wire.OutcomeFailed).AssertNotified("Check failed").AssertMounted(1)
	client.AssertDatabaseHas("posts", db.Values{"id": p.ID, "title": "Original"})

	list.MountAction("check", p).SetActionData(tungstentest.State{"code": "commit"}).CallAction().
		AssertOutcome(wire.OutcomeHalted).AssertMounted(1)
	client.AssertDatabaseHas("posts", db.Values{"id": p.ID, "title": "Checked"})

	list.MountAction("check", p).SetActionData(tungstentest.State{"code": "redirect"}).CallAction().
		AssertRedirectedTo("/admin/events")
}

func TestPageHeaderActionsRunOnTheirPage(t *testing.T) {
	client := newClient(t)
	p := client.Create(testapp.Posts, post("Lock me"))
	admin := adminPanel(t, client)

	admin.Edit("posts", p).MountAction("feature").CallAction().AssertNotified("Done")
	client.AssertDatabaseHas("posts", db.Values{"id": p.ID, "featured": true})
	admin.Edit("posts", p).AssertActionHidden("feature")

	other := client.Create(testapp.Posts, post("Delete me"))
	admin.Edit("posts", other).MountAction("delete").CallAction().
		AssertNotified("Deleted").
		AssertRedirectedTo("/admin/posts")
	client.AssertModelMissing(&other)
}

func TestARateLimitedActionRefusesExtraRuns(t *testing.T) {
	client := newClient(t)
	list := adminPanel(t, client).List("posts")

	for range 2 {
		list.MountAction("announce").SetActionData(tungstentest.State{"message": "Hi"}).CallAction().
			AssertNotified("Announced: Hi")
	}
	list.MountAction("announce").SetActionData(tungstentest.State{"message": "Hi"}).CallAction().
		AssertOutcome(wire.OutcomeFailed).
		AssertNotified("Too many attempts")
}

func TestAWizardInAModalValidatesEachStep(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).List("events").MountAction("plan").
		ValidateStep("Details").AssertHasActionErrors("name").
		SetActionData(tungstentest.State{"name": "Launch"}).
		ValidateStep("Details").AssertHasNoActionErrors().
		SetActionData(tungstentest.State{"starts_at": "2026-12-10T10:00:00Z", "ends_at": "2026-12-10T09:00:00Z"}).
		ValidateStep("Schedule").AssertHasActionErrors("ends_at").
		SetActionData(tungstentest.State{"ends_at": "2026-12-10T12:00:00Z"}).
		CallAction().
		AssertHasNoActionErrors().
		AssertMounted(0)
	client.AssertDatabaseHas("events", db.Values{"name": "Launch"})
}

func TestASimpleResourceCreatesEditsAndViewsInModals(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	existing := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Go"; c.Slug = "go" })

	list := admin.List("categories")
	create := list.MountAction("create")
	if create.Form().Operation != "create" {
		t.Errorf("the create modal's operation is %q", create.Form().Operation)
	}
	// The name is live: it fills the slug, as on a page form.
	create.SetActionData(tungstentest.State{"name": "Go"}).
		AssertActionData(tungstentest.State{"slug": "go"}).
		CallAction().
		AssertHasActionErrors("name").
		AssertMounted(1)
	create.SetActionData(tungstentest.State{"name": "Rust", "slug": "rust", "description": "Crabs"}).
		CallAction().
		AssertNotified("Created").
		AssertMounted(0)
	client.AssertDatabaseHas("categories", db.Values{"name": "Rust", "slug": "rust"})

	list.MountAction("edit", existing).
		AssertActionData(tungstentest.State{"name": "Go", "slug": "go"}).
		SetActionData(tungstentest.State{"description": "Gophers"}).
		CallAction().
		AssertNotified("Saved")
	client.AssertDatabaseHas("categories", db.Values{"id": existing.ID, "description": "Gophers"})

	view := list.MountAction("view", existing).AssertActionData(tungstentest.State{"name": "Go"})
	var viewProps wire.ActionProps
	tungstentest.DecodeProps(t, view.Node(), &viewProps)
	if m := viewProps.Modal; m == nil || m.SubmitLabel != "" || m.CancelLabel != "Close" {
		t.Errorf("the view modal is %+v, want no submit button", m)
	}
	for _, node := range view.Form().Form {
		if node.Disabled == nil {
			t.Errorf("the view modal's %s is not disabled", node.ID)
		}
	}
	view.CallAction().AssertStatus(http.StatusForbidden)

	admin.Client().Get("/admin/categories/create").AssertStatus(http.StatusNotFound)
	admin.Client().Get("/admin/categories/" + strconv.FormatInt(existing.ID, 10) + "/edit").AssertStatus(http.StatusNotFound)
}

func TestALiveFieldInAModalIsEvaluatedForItsAction(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).List("categories").MountAction("create").
		SetActionData(tungstentest.State{"name": "Hello World"}).
		AssertActionData(tungstentest.State{"slug": "hello-world"})
}

func TestDeepLinkableActionsSaySo(t *testing.T) {
	client := newClient(t)
	client.Create(testapp.Posts)

	node := adminPanel(t, client).List("posts").TableNode()
	for _, a := range node.Slots["recordActions"] {
		var props wire.ActionProps
		tungstentest.DecodeProps(t, a, &props)
		if want := props.Name == "change_status"; props.DeepLinkable != want {
			t.Errorf("%s: deepLinkable is %v", a.ID, props.DeepLinkable)
		}
		if props.Name == "change_status" && (props.Modal == nil || !props.Modal.SlideOver) {
			t.Errorf("%s: the modal is %+v, want a slide-over", a.ID, props.Modal)
		}
	}
}

func TestActionsPlacedInAFormRunOnItsRecord(t *testing.T) {
	client := newClient(t)
	p := client.Create(testapp.Posts, post("Before"))
	admin := adminPanel(t, client)

	admin.Create("posts").AssertActionHidden("retitle")
	edit := admin.Edit("posts", p)
	modal := edit.MountAction("retitle")
	if id := modal.Node().ID; id != "form.actions.1.retitle" {
		t.Errorf("the action's ID is %q", id)
	}
	modal.
		CallAction().
		AssertHasActionErrors("new_title").
		AssertPageErrors().
		SetActionData(tungstentest.State{"new_title": "After"}).
		CallAction().
		AssertOutcome(wire.OutcomeSuccess)
	client.AssertDatabaseHas("posts", db.Values{"id": p.ID, "title": "After"})
}
