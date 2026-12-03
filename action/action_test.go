package action_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

type post struct{ ID int64 }

func props(t *testing.T, node wire.Node) wire.ActionProps {
	t.Helper()

	p, ok := node.Props.(wire.ActionProps)
	if !ok {
		t.Fatalf("%s has props %T", node.ID, node.Props)
	}

	return lang.Localize(context.Background(), p)
}

func TestAnActionWithASchemaOpensAModal(t *testing.T) {
	a := action.New("announce").
		Schema(form.TextInput("message")).
		SlideOver().
		Color(theme.Danger).
		ModalHeading("Announce").
		Handle(func(action.Context) error { return nil })
	node, ok := a.Node(action.NewContext(context.Background(), nil), "page.announce", nil)
	if !ok {
		t.Fatal("the action is hidden")
	}
	p := props(t, node)
	if p.Modal == nil || !p.Modal.SlideOver || p.Modal.Width != "md" || p.Modal.SubmitLabel != "Announce" || p.Modal.CancelLabel != "Cancel" || !p.Modal.Danger {
		t.Errorf("the modal is %+v", p.Modal)
	}
	if p.RequiresConfirmation {
		t.Error("a modal form needs no confirmation")
	}
}

func TestAConfirmationOnlyActionHasNoModalForm(t *testing.T) {
	a := action.New("purge").RequiresConfirmation().Handle(func(action.Context) error { return nil })
	node, _ := a.Node(action.NewContext(context.Background(), nil), "page.purge", nil)
	if p := props(t, node); p.Modal != nil || !p.RequiresConfirmation {
		t.Errorf("the props are %+v", p)
	}
}

func TestAViewOnlyModalHasNoSubmitAndDoesNotRun(t *testing.T) {
	a := action.New("details").ViewOnly()
	c := action.NewContext(context.Background(), nil)
	node, _ := a.Node(c, "page.details", nil)
	if p := props(t, node); p.Modal == nil || p.Modal.SubmitLabel != "" || p.Modal.CancelLabel != "Close" {
		t.Errorf("the modal is %+v", p.Modal)
	}
	if _, err := a.Run(c, nil); !errors.Is(err, action.ErrNotRunnable) {
		t.Errorf("Run = %v", err)
	}
}

func TestHaltAndCancelAreInterrupts(t *testing.T) {
	c := action.NewContext(context.Background(), nil)
	cases := []struct {
		err    error
		status wire.OutcomeStatus
		commit bool
	}{
		{c.Halt(), wire.OutcomeHalted, false},
		{c.Halt(action.Commit), wire.OutcomeHalted, true},
		{c.Cancel(), wire.OutcomeCancelled, false},
	}
	for _, tc := range cases {
		i, ok := action.Interrupted(tc.err)
		if !ok || i.Status != tc.status || i.Commit != tc.commit {
			t.Errorf("Interrupted(%v) = %+v, %v", tc.err, i, ok)
		}
	}
	if _, ok := action.Interrupted(errors.New("boom")); ok {
		t.Error("a plain error is an interrupt")
	}
}

func TestTheContextCarriesRedirectsAndCancelParents(t *testing.T) {
	c := action.NewContext(context.Background(), nil)
	c.Redirect("/admin/posts")
	c.CancelParents()
	if c.RedirectURL() != "/admin/posts" || !c.CancelsParents() {
		t.Errorf("redirect %q, cancel parents %v", c.RedirectURL(), c.CancelsParents())
	}
	a := action.New("go").SuccessRedirect("/elsewhere")
	if got := action.SuccessRedirect(a, c); got != "/admin/posts" {
		t.Errorf("the handler's redirect loses to %q", got)
	}
	if got := action.SuccessRedirect(a, action.NewContext(context.Background(), nil)); got != "/elsewhere" {
		t.Errorf("SuccessRedirect = %q", got)
	}
}

func TestCheckRejectsPlaceholdersAndBadFooters(t *testing.T) {
	var f action.Factory[post]
	for _, a := range []action.Any{f.ForceDeleteAction(), f.RestoreAction()} {
		if err := action.Check(a); err == nil || !strings.Contains(err.Error(), "soft deletes") {
			t.Errorf("Check(%s) = %v", a.Name(), err)
		}
	}

	noop := func(action.Context) error { return nil }
	parent := action.New("parent").Handle(noop).ModalFooterActions(
		action.New("child").Handle(noop),
		action.New("child").Handle(noop),
		f.BulkAction("bulk").Handle(func(action.Context, []post) error { return nil }),
	)
	err := action.Check(parent)
	if err == nil || !strings.Contains(err.Error(), `two footer actions named "child"`) || !strings.Contains(err.Error(), `footer action "bulk"`) {
		t.Errorf("Check = %v", err)
	}
	if child, ok := action.FindFooter(parent, "child"); !ok || child.Name() != "child" {
		t.Error("FindFooter missed the child")
	}
	if got := action.ChildID("table.main.record.edit", "preview"); got != "table.main.record.edit/preview" {
		t.Errorf("ChildID = %q", got)
	}
}
