package tungstentest

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// actionPage is a page tester that actions can be mounted on: a list or a
// form page.
type actionPage interface {
	tester() *PanelTester
	wirePage() wire.Page
	// referer is the page's URL, where a run redirects back to.
	referer() string
	// rows returns the table's rows, or nil on a page without a table.
	rows() []wire.Row
	// selection returns the records selected for bulk actions, or nil.
	selection() *wire.Selection
	// ran keeps the response of an action run.
	ran(res *webtest.Response)
	// tableID is the ID of the page's table whose record actions a name
	// with a record refers to.
	tableID() string
}

// ActionTester is an action mounted on a page, as when its modal is open in
// the browser. Actions mounted from its modal's footer stack on top of it,
// as nested modals do (ADR-007).
type ActionTester struct {
	page   actionPage
	frames []mounted
	res    *webtest.Response
	// errs are the validation errors of the last run or step check.
	errs map[string]string
	// outcome is the outcome the last run flashed.
	outcome *wire.ActionOutcome
}

// mounted is one modal on the stack.
type mounted struct {
	node      wire.Node
	recordKey string
	selection *wire.Selection
	state     State
	mount     wire.MountResult
}

// MountAction opens the action named name, as clicking its button does:
// the record action on rec when rec is given, else the page's header action
// or the table's header, bulk or form action with that name. A full action
// ID, such as "table.main.header.export", also works. An action with a modal
// form is mounted on the server, which fills the form. The test fails when
// the user can't see the action.
func (l *ListTester) MountAction(name string, rec ...any) *ActionTester {
	l.p.t.Helper()

	return mountOn(l, name, rec)
}

// MountAction opens the page's header action or form action named name, as
// ListTester.MountAction does.
func (f *FormTester) MountAction(name string) *ActionTester {
	f.p.t.Helper()

	return mountOn(f, name, nil)
}

// AssertActionHidden fails the test unless the user can't see the action
// named name: on rec's row when rec is given, else in the page.
func (l *ListTester) AssertActionHidden(name string, rec ...any) *ListTester {
	l.p.t.Helper()

	assertHidden(l, name, rec)

	return l
}

// AssertActionVisible fails the test unless the user can see the action
// named name: on rec's row when rec is given, else in the page.
func (l *ListTester) AssertActionVisible(name string, rec ...any) *ListTester {
	l.p.t.Helper()

	if _, _, ok := findOn(l, name, rec); !ok {
		l.p.t.Errorf("tungstentest: the action %q is hidden", name)
	}

	return l
}

// AssertActionHidden fails the test unless the user can't see the action
// named name in the page.
func (f *FormTester) AssertActionHidden(name string) *FormTester {
	f.p.t.Helper()

	assertHidden(f, name, nil)

	return f
}

// AssertActionVisible fails the test unless the user can see the action
// named name in the page.
func (f *FormTester) AssertActionVisible(name string) *FormTester {
	f.p.t.Helper()

	if _, _, ok := findOn(f, name, nil); !ok {
		f.p.t.Errorf("tungstentest: the action %q is hidden", name)
	}

	return f
}

// AssertActionDisabled fails the test unless the action named name is
// shown disabled, saying reason: on rec's row when rec is given, else in
// the page. An action the user is denied with a reason is shown so.
func (l *ListTester) AssertActionDisabled(name, reason string, rec ...any) *ListTester {
	l.p.t.Helper()

	assertDisabled(l, name, reason, rec)

	return l
}

// AssertActionDisabled fails the test unless the action named name is
// shown disabled in the page, saying reason.
func (f *FormTester) AssertActionDisabled(name, reason string) *FormTester {
	f.p.t.Helper()

	assertDisabled(f, name, reason, nil)

	return f
}

func assertDisabled(page actionPage, name, reason string, rec []any) {
	t := page.tester().t
	t.Helper()

	var got []string
	if len(rec) > 0 {
		key := keyOf(t, rec[0])
		for _, row := range page.rows() {
			if a, ok := row.Actions[name]; ok && row.Key == key {
				if a.Disabled && a.Tooltip == reason {
					return
				}
				got = append(got, fmt.Sprintf("%+v", a))
			}
		}
	} else {
		p := page.wirePage()
		walkActions(append(slices.Clip(p.Actions), p.Body...), func(n wire.Node, slot string) {
			if slot != "recordActions" && (n.ID == name || actionName(n) == name) {
				got = append(got, propString(n, "tooltip"))
			}
		})
		if slices.Contains(got, reason) && reason != "" {
			return
		}
	}
	t.Errorf("tungstentest: the action %q is %v, want it disabled saying %q", name, got, reason)
}

func assertHidden(page actionPage, name string, rec []any) {
	t := page.tester().t
	t.Helper()

	if node, _, ok := findOn(page, name, rec); ok {
		t.Errorf("tungstentest: the action %s is visible", node.ID)
	}
}

func mountOn(page actionPage, name string, rec []any) *ActionTester {
	t := page.tester().t
	t.Helper()

	node, key, ok := findOn(page, name, rec)
	if !ok {
		t.Fatalf("tungstentest: the page shows no action %q the user can use", name)
	}
	a := &ActionTester{page: page}
	m := mounted{node: node, recordKey: key, state: State{}}
	if strings.Contains(node.ID, ".bulk.") {
		m.selection = page.selection()
	} else if sel := tableQuery(page, node); sel != nil {
		m.selection = sel
	}
	a.push(m)

	return a
}

// findOn finds the action named name that the user can see on page, and
// the key of the record it acts on.
func findOn(page actionPage, name string, rec []any) (wire.Node, string, bool) {
	t := page.tester().t
	t.Helper()

	p := page.wirePage()
	if len(rec) > 0 {
		key := keyOf(t, rec[0])
		id := name
		if !strings.Contains(id, ".") {
			id = "table." + page.tableID() + ".record." + name
		}
		node, ok := findNode(p.Body, id)
		if !ok {
			return wire.Node{}, "", false
		}
		for _, row := range page.rows() {
			if state, ok := row.Actions[actionName(node)]; ok && row.Key == key && !state.Disabled {
				return node, key, true
			}
		}
		return wire.Node{}, "", false
	}

	var found []wire.Node
	nodes := append(slices.Clip(p.Actions), p.Body...)
	walkActions(nodes, func(n wire.Node, slot string) {
		if slot == "recordActions" || slot == "bulkActions" && page.selection() == nil {
			return
		}
		// A disabled action is shown but can't be used, as on a row.
		if (n.ID == name || actionName(n) == name && !strings.Contains(name, ".")) && propString(n, "tooltip") == "" {
			found = append(found, n)
		}
	})
	switch len(found) {
	case 0:
		return wire.Node{}, "", false
	case 1:
		return found[0], "", true
	}
	ids := make([]string, len(found))
	for i, n := range found {
		ids[i] = n.ID
	}
	t.Fatalf("tungstentest: %d actions are named %q (%s); pass the action's ID instead", len(found), name, strings.Join(ids, ", "))

	return wire.Node{}, "", false
}

// walkActions visits every action node in nodes and their children and
// slots, with the name of the slot it is in.
func walkActions(nodes []wire.Node, visit func(n wire.Node, slot string)) {
	var walk func(nodes []wire.Node, slot string)
	walk = func(nodes []wire.Node, slot string) {
		for _, n := range nodes {
			if n.Type == "action" {
				visit(n, slot)
			}
			walk(n.Children, "")
			for _, name := range slices.Sorted(maps.Keys(n.Slots)) {
				walk(n.Slots[name], name)
			}
		}
	}
	walk(nodes, "")
}

func findNode(nodes []wire.Node, id string) (wire.Node, bool) {
	var found wire.Node
	ok := false
	walkActions(nodes, func(n wire.Node, _ string) {
		if n.ID == id {
			found, ok = n, true
		}
	})

	return found, ok
}

func actionName(n wire.Node) string { return propString(n, "name") }

func actionModal(n wire.Node) *wire.ActionModal {
	var props wire.ActionProps
	encoded, err := json.Marshal(n.Props)
	if err == nil {
		err = json.Unmarshal(encoded, &props)
	}
	if err != nil {
		return nil
	}

	return props.Modal
}

// push mounts m on top of the stack: an action with a modal form asks the
// server for the form and its state, as the browser does.
func (a *ActionTester) push(m mounted) {
	t := a.page.tester().t
	t.Helper()

	a.frames = append(a.frames, m)
	if actionModal(m.node) == nil {
		return
	}
	body, err := json.Marshal(wire.MountRequest{PageRef: a.pageRef(), ActionCall: a.call()})
	if err != nil {
		t.Fatalf("tungstentest: %v", err)
	}
	res := a.page.tester().sendJSON(a.page.tester().path+"/-/actions/mount", body)
	if res.Status != http.StatusOK {
		t.Fatalf("tungstentest: mounting %s answered %d:\n%s", m.node.ID, res.Status, excerpt(res.Body))
	}
	top := &a.frames[len(a.frames)-1]
	if err := json.Unmarshal([]byte(res.Body), &top.mount); err != nil {
		t.Fatalf("tungstentest: the mount result doesn't decode: %v", err)
	}
	top.state = State(top.mount.Data)
	if top.state == nil {
		top.state = State{}
	}
}

func (a *ActionTester) top() *mounted { return &a.frames[len(a.frames)-1] }

func (a *ActionTester) pageRef() wire.PageRef {
	p := a.page.wirePage()

	return wire.PageRef{Route: p.Route, PageKey: p.RecordKey, Signature: p.Signature}
}

// call names the top action, with the actions under it and their state.
func (a *ActionTester) call() wire.ActionCall {
	bottom := a.frames[0]
	call := wire.ActionCall{Action: a.top().node.ID, RecordKey: bottom.recordKey, Selection: bottom.selection}
	for _, f := range a.frames[:len(a.frames)-1] {
		call.Stack = append(call.Stack, wire.ActionFrame{Action: f.node.ID, Data: f.state})
	}

	return call
}

// MountAction opens the action named name from the footer of the top
// modal, on top of it.
func (a *ActionTester) MountAction(name string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if len(a.frames) == 0 {
		t.Fatalf("tungstentest: no modal is open to mount %q from", name)
	}
	for _, n := range a.top().mount.Footer {
		if actionName(n) == name || n.ID == name {
			a.push(mounted{node: n, recordKey: a.frames[0].recordKey, selection: a.frames[0].selection, state: State{}})
			return a
		}
	}
	t.Fatalf("tungstentest: the modal of %s has no footer action %q the user can use", a.top().node.ID, name)

	return a
}

// AssertActionHidden fails the test unless the top modal's footer leaves
// out the action named name.
func (a *ActionTester) AssertActionHidden(name string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	for _, n := range a.top().mount.Footer {
		if actionName(n) == name {
			t.Errorf("tungstentest: the footer action %s is visible", n.ID)
		}
	}

	return a
}

// SetActionData sets fields of the top modal's form, by state path, as a
// user would.
func (a *ActionTester) SetActionData(state State) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if len(a.frames) == 0 {
		t.Fatalf("tungstentest: no modal is open")
	}
	for _, path := range slices.Sorted(maps.Keys(state)) {
		schema.State(a.top().state).Set(path, state[path])
		live := false
		walkNodes(a.top().mount.Form, func(n wire.Node) {
			live = live || n.Path == templateOf(path) && n.Live != nil
		})
		if live {
			a.eval(path)
		}
	}

	return a
}

// eval sends a change of the live field at path in the top modal to the
// server, as the browser does, and applies the answer.
func (a *ActionTester) eval(path string) {
	p := a.page.tester()
	p.t.Helper()

	top := a.top()
	call := a.call()
	body, err := json.Marshal(wire.EvalRequest{PageRef: a.pageRef(), Schema: top.mount.Schema, Changed: path, State: top.state, Mounted: &call})
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	res := p.sendJSON(p.path+"/-/eval", body)
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: evaluating %q in %s answered %d:\n%s", path, top.node.ID, res.Status, excerpt(res.Body))
	}
	var result wire.EvalResult
	if err := json.Unmarshal([]byte(res.Body), &result); err != nil {
		p.t.Fatalf("tungstentest: the eval response doesn't decode: %v", err)
	}
	for key, v := range result.Set {
		schema.State(top.state).Set(key, v)
	}
	for _, node := range result.Patch {
		if node.Scope == "" {
			top.mount.Form = patch(top.mount.Form, node)
		}
	}
}

// CallAction submits the top modal, or runs an action without one, as
// confirming does. It follows the redirect. When the action succeeds or is
// cancelled, its modal closes, with the ones under it when it cancels its
// parents; on errors, or when it halts or fails, it stays open.
func (a *ActionTester) CallAction() *ActionTester {
	p := a.page.tester()
	p.t.Helper()

	if len(a.frames) == 0 {
		p.t.Fatalf("tungstentest: no action is mounted")
	}
	top := a.top()
	run := wire.ActionRun{PageRef: a.pageRef(), ActionCall: a.call(), Data: top.state}
	body, err := json.Marshal(run)
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	header := http.Header{
		"Referer":             {a.page.referer()},
		"X-Inertia-Error-Bag": {"action:" + top.node.ID},
	}
	if id, ok := strings.CutPrefix(a.frames[0].node.ID, "table."); ok {
		table, _, _ := strings.Cut(id, ".")
		header.Set("X-Inertia-Partial-Component", "tungsten/Page")
		header.Set("X-Inertia-Partial-Data", "data.tables."+table)
	}
	a.res = p.visit(http.MethodPost, p.path+"/-/actions/run", body, header)
	a.page.ran(a.res)
	a.errs, a.outcome = map[string]string{}, nil
	if a.res.Status != http.StatusOK || !strings.HasPrefix(strings.TrimSpace(a.res.Body), "{") {
		return a
	}

	a.errs = bagErrors(p.t, a.res, "action:"+top.node.ID)
	var flashed struct {
		Flash map[string]wire.Flash `json:"flash"`
	}
	if err := json.Unmarshal([]byte(a.res.Body), &flashed); err == nil {
		a.outcome = flashed.Flash["tungsten"].Action
	}
	if len(a.errs) > 0 || a.outcome == nil || a.outcome.Action != top.node.ID {
		return a
	}
	switch a.outcome.Status {
	case wire.OutcomeSuccess:
		a.frames = a.frames[:len(a.frames)-1]
		if a.outcome.CancelParents {
			a.frames = nil
		}
	case wire.OutcomeCancelled:
		a.frames = a.frames[:len(a.frames)-1]
	}

	return a
}

// bagErrors reads the validation errors in the error bag named bag.
func bagErrors(t interface {
	Helper()
	Fatalf(string, ...any)
}, res *webtest.Response, bag string) map[string]string {
	t.Helper()

	var page struct {
		Props struct {
			Errors map[string]any `json:"errors"`
		} `json:"props"`
	}
	if err := json.Unmarshal([]byte(res.Body), &page); err != nil {
		t.Fatalf("tungstentest: the response isn't an Inertia page: %v", err)
	}
	out := map[string]string{}
	inBag, _ := page.Props.Errors[bag].(map[string]any)
	for field, message := range inBag {
		switch m := message.(type) {
		case string:
			out[field] = m
		case []any:
			if len(m) > 0 {
				out[field] = fmt.Sprint(m[0])
			}
		}
	}

	return out
}

// ValidateStep checks the wizard step labelled step, or with that node ID,
// in the top modal's form, as the browser does before leaving it.
func (a *ActionTester) ValidateStep(step string) *ActionTester {
	p := a.page.tester()
	p.t.Helper()

	id := ""
	walkNodes(a.top().mount.Form, func(n wire.Node) {
		if n.Type == "layout.step" && (n.ID == step || propString(n, "label") == step) {
			id = n.ID
		}
	})
	if id == "" {
		p.t.Fatalf("tungstentest: the modal has no step %q", step)
	}
	call := a.call()
	body, err := json.Marshal(wire.StepRequest{PageRef: a.pageRef(), Schema: a.top().mount.Schema, Step: id, State: a.top().state, Mounted: &call})
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	res := p.sendJSON(p.path+"/-/validate-step", body)
	a.errs = map[string]string{}
	switch res.Status {
	case http.StatusNoContent:
	case http.StatusUnprocessableEntity:
		var failed struct {
			Errors map[string][]string `json:"errors"`
		}
		if err := json.Unmarshal([]byte(res.Body), &failed); err != nil {
			p.t.Fatalf("tungstentest: the step's errors don't decode: %v", err)
		}
		for field, messages := range failed.Errors {
			if len(messages) > 0 {
				a.errs[field] = messages[0]
			}
		}
	default:
		p.t.Fatalf("tungstentest: validating step %q answered %d:\n%s", step, res.Status, excerpt(res.Body))
	}

	return a
}

// Response returns the last run's response, after redirects.
func (a *ActionTester) Response() *webtest.Response { return a.res }

// Form returns the top modal's form, as the mount endpoint sent it.
func (a *ActionTester) Form() wire.MountResult { return a.top().mount }

// Node returns the top modal's action node, as the page sent it.
func (a *ActionTester) Node() wire.Node { return a.top().node }

// Data returns the top modal's form state.
func (a *ActionTester) Data() State { return a.top().state }

// AssertActionData fails the test unless the top modal's state holds each
// given value, such as what the server filled it with.
func (a *ActionTester) AssertActionData(want State) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if len(a.frames) == 0 {
		t.Fatalf("tungstentest: no modal is open")
	}
	got := a.top().state
	for _, key := range slices.Sorted(maps.Keys(want)) {
		value, _ := schema.State(got).Path(key)
		if !sameJSON(value, want[key]) {
			t.Errorf("tungstentest: the modal's %q is %#v, want %#v", key, value, want[key])
		}
	}

	return a
}

// AssertHasActionErrors fails the test unless each field of the modal has
// a validation error.
func (a *ActionTester) AssertHasActionErrors(fields ...string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if len(a.errs) == 0 {
		t.Errorf("tungstentest: the action has no errors, want errors for %v (status %d)", fields, a.status())
	}
	for _, field := range fields {
		if _, ok := a.errs[field]; !ok {
			t.Errorf("tungstentest: %q has no error; the errors are %v", field, a.errs)
		}
	}

	return a
}

// AssertHasNoActionErrors fails the test if the modal has validation
// errors.
func (a *ActionTester) AssertHasNoActionErrors() *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if len(a.errs) > 0 {
		t.Errorf("tungstentest: the action has errors %v", a.errs)
	}

	return a
}

// AssertPageErrors fails the test unless the page's own form has exactly
// the given errors, in its default bag, after the last run.
func (a *ActionTester) AssertPageErrors(fields ...string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	var page struct {
		Props struct {
			Errors map[string]any `json:"errors"`
		} `json:"props"`
	}
	if err := json.Unmarshal([]byte(a.res.Body), &page); err != nil {
		t.Fatalf("tungstentest: the response isn't an Inertia page: %v", err)
	}
	var got []string
	for field, value := range page.Props.Errors {
		if _, bag := value.(map[string]any); !bag {
			got = append(got, field)
		}
	}
	slices.Sort(got)
	want := slices.Sorted(slices.Values(fields))
	if !slices.Equal(got, want) {
		t.Errorf("tungstentest: the page form's errors are %v, want %v", got, want)
	}

	return a
}

// AssertNotified fails the test unless the last run flashed a notification
// titled title.
func (a *ActionTester) AssertNotified(title string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	assertNotified(t, a.res, title)

	return a
}

// AssertOutcome fails the test unless the last run ended with status:
// "success", "halted", "cancelled" or "failed".
func (a *ActionTester) AssertOutcome(status wire.OutcomeStatus) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	switch {
	case a.outcome == nil:
		t.Errorf("tungstentest: the run flashed no outcome (status %d, errors %v)", a.status(), a.errs)
	case a.outcome.Status != status:
		t.Errorf("tungstentest: the run's outcome is %q, want %q", a.outcome.Status, status)
	}

	return a
}

// AssertMounted fails the test unless n modals are open.
func (a *ActionTester) AssertMounted(n int) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if len(a.frames) != n {
		ids := make([]string, len(a.frames))
		for i, f := range a.frames {
			ids[i] = f.node.ID
		}
		t.Errorf("tungstentest: %d modals are open (%v), want %d", len(a.frames), ids, n)
	}

	return a
}

// AssertStatus fails the test unless the last run answered status, after
// redirects.
func (a *ActionTester) AssertStatus(status int) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if a.status() != status {
		t.Errorf("tungstentest: the run answered %d, want %d:\n%s", a.status(), status, excerpt(a.res.Body))
	}

	return a
}

// AssertRedirectedTo fails the test unless the last run redirected to path.
func (a *ActionTester) AssertRedirectedTo(path string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	if a.res == nil || len(a.res.Redirects) == 0 {
		t.Errorf("tungstentest: the run did not redirect")
		return a
	}
	if got := a.res.Redirects[len(a.res.Redirects)-1].Header.Get("Location"); got != path {
		t.Errorf("tungstentest: redirected to %q, want %q", got, path)
	}

	return a
}

func (a *ActionTester) status() int {
	if a.res == nil {
		return 0
	}

	return a.res.Status
}

// ActionRun returns the body that runs the action with ID id on the record
// with key recordKey from the page, for tests that tamper with it.
func (l *ListTester) ActionRun(id, recordKey string) wire.ActionRun {
	return l.run(id, recordKey, nil)
}

// ActionRun returns the body that runs the action with ID id from the
// page, for tests that tamper with it.
func (f *FormTester) ActionRun(id string) wire.ActionRun {
	return wire.ActionRun{PageRef: f.pageRef(), ActionCall: wire.ActionCall{Action: id}, Data: map[string]any{}}
}

// RunAction posts run to the panel's action endpoint as it is, for tests of
// forged or tampered requests, and returns the response.
func (f *FormTester) RunAction(run wire.ActionRun) *webtest.Response {
	f.p.t.Helper()

	body, err := json.Marshal(run)
	if err != nil {
		f.p.t.Fatalf("tungstentest: %v", err)
	}

	return f.p.visit(http.MethodPost, f.p.path+"/-/actions/run", body, http.Header{"Referer": {f.target}})
}

// MountRequest posts m to the panel's mount endpoint as it is, for tests of
// forged requests, and returns the response.
func (p *PanelTester) MountRequest(m wire.MountRequest) *webtest.Response {
	p.t.Helper()

	body, err := json.Marshal(m)
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}

	return p.sendJSON(p.path+"/-/actions/mount", body)
}

func (l *ListTester) tester() *PanelTester { return l.p }

func (l *ListTester) wirePage() wire.Page { return l.page }

func (l *ListTester) referer() string { return l.url() }

func (l *ListTester) rows() []wire.Row { return l.Table().Rows }

func (l *ListTester) selection() *wire.Selection {
	if l.sel == nil {
		return nil
	}
	sel := *l.sel
	if sel.All {
		sel.Query = l.query.Encode()
	}

	return &sel
}

func (l *ListTester) ran(res *webtest.Response) { l.res = res }

func (l *ListTester) tableID() string { return "main" }

func (f *FormTester) tester() *PanelTester { return f.p }

func (f *FormTester) wirePage() wire.Page { return f.page }

func (f *FormTester) referer() string { return f.target }

func (f *FormTester) rows() []wire.Row { return nil }

func (f *FormTester) selection() *wire.Selection { return nil }

func (f *FormTester) ran(res *webtest.Response) { f.res = res }

func (f *FormTester) tableID() string { return "main" }

// PropString returns the string prop named key of node, or "".
func PropString(node wire.Node, key string) string { return propString(node, key) }
