package resource

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

// Actions are addressed by node ID (ADR-007): "page.<name>" in a page's
// header, "table.main.{record,header,bulk}.<name>" in the list's table,
// "<component ID>.<name>" in a form's layout.Actions, and a nested action
// by its parent's ID, a slash and its name. Every request that names an
// action, whether it mounts, runs, evaluates or validates a step, resolves
// the whole stack again from the server's own definitions and re-checks
// each entry, so nothing but IDs, keys and form state is taken from the
// browser.

var errUnknownAction error = &action.Error{Status: http.StatusForbidden, Message: lang.Key("actions.unavailable")}

// pageCtx is the page an action request comes from, already authorized.
type pageCtx[T any] struct {
	kind PageKind
	c    Context
	// rec is the edit page's record.
	rec *T
}

// pageFor authorizes the page that ref names, as opening it would.
func (r *Resource[T]) pageFor(req *web.Request, ref wire.PageRef) (pageCtx[T], error) {
	if r.relation != nil {
		// The owner's resource has authorized its edit page, and bound
		// this relation manager to the page's record. The manager's own
		// ViewAny is checked on every request, as it is for its tab, so a
		// user who can't see the tab can't reach its actions either.
		c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
		return pageCtx[T]{kind: ListPage, c: c}, r.can(c, ViewAny, nil)
	}
	switch ref.Route {
	case r.routeName("index"):
		c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
		return pageCtx[T]{kind: ListPage, c: c}, r.can(c, ViewAny, nil)
	case r.routeName("create"):
		c := Context{Context: req, Operation: schema.Create, Panel: r.host.ID(), Page: CreatePage}
		if r.config.Simple {
			return pageCtx[T]{}, errUnknownAction
		}
		return pageCtx[T]{kind: CreatePage, c: c}, r.can(c, Create, nil)
	case r.routeName("edit"):
		c := Context{Context: req, Operation: schema.Edit, Panel: r.host.ID(), Page: EditPage}
		if r.config.Simple {
			return pageCtx[T]{}, errUnknownAction
		}
		rec, err := r.find(req, ref.PageKey)
		if err != nil {
			return pageCtx[T]{}, err
		}
		return pageCtx[T]{kind: EditPage, c: c, rec: &rec}, r.can(c, Update, &rec)
	case r.routeName("view"):
		c := Context{Context: req, Operation: schema.View, Panel: r.host.ID(), Page: ViewPage}
		if !r.hasViewPage() {
			return pageCtx[T]{}, errUnknownAction
		}
		rec, err := r.find(req, ref.PageKey)
		if err != nil {
			return pageCtx[T]{}, err
		}
		return pageCtx[T]{kind: ViewPage, c: c, rec: &rec}, r.can(c, View, &rec)
	}

	return pageCtx[T]{}, errUnknownAction
}

// headerNodes renders the page's header actions that the user may see.
func (r *Resource[T]) headerNodes(p pageCtx[T]) []wire.Node {
	env := r.env(p)
	nodes := []wire.Node{}
	for _, a := range r.headerActions(p.kind) {
		c := action.NewContext(p.c, nil)
		c.Record = recordAny(p.rec)
		id := "page." + a.Name()
		var (
			node wire.Node
			ok   bool
		)
		switch x := a.(type) {
		case *action.Action:
			node, ok = x.Node(c, id, env)
		case *action.RecordAction[T]:
			if p.rec != nil {
				node, ok = x.PageNode(c, id, env, *p.rec)
			}
		}
		if ok {
			nodes = append(nodes, node)
		}
	}

	return nodes
}

// frame is one action on a resolved stack.
type frame struct {
	id  string
	act action.Any
	c   action.Context
}

// stack is a resolved action stack, bottom first: the action named in a
// request and the actions under it, each found in the server's
// definitions, given its record and authorized.
type stack[T any] struct {
	page   pageCtx[T]
	env    action.Env[T]
	frames []frame
	// rec is the record the stack acts on: the row's, or the edit page's.
	rec *T
	// table and sel are set for a bulk action.
	table *table.Table[T]
	sel   *wire.Selection
}

func (s *stack[T]) top() *frame { return &s.frames[len(s.frames)-1] }

// resolve finds the action call names on the page ref names, with every
// action under it, and checks each is visible and allowed for the user.
// data is the top action's form state. A failure is a 403 or 404 error.
func (r *Resource[T]) resolve(req *web.Request, ref wire.PageRef, call wire.ActionCall, data map[string]any) (*stack[T], error) {
	p, err := r.pageFor(req, ref)
	if err != nil {
		return nil, err
	}
	ids := strings.Split(call.Action, "/")
	if len(call.Stack) != len(ids)-1 {
		return nil, errUnknownAction
	}
	for i, f := range call.Stack {
		if f.Action != strings.Join(ids[:i+1], "/") {
			return nil, errUnknownAction
		}
	}

	s := &stack[T]{page: p, env: r.env(p), rec: p.rec}
	root, err := r.rootAction(req, s, ids[0], call)
	if err != nil {
		return nil, err
	}

	s.frames = make([]frame, 0, len(ids))
	current := root
	for i := range ids {
		if i > 0 {
			child, ok := action.FindFooter(current, ids[i])
			if !ok {
				return nil, errUnknownAction
			}
			current = child
		}
		state := data
		if i < len(ids)-1 {
			state = call.Stack[i].Data
		}
		c := action.NewContext(req, state)
		c.Record = recordAny(s.rec)
		if i > 0 {
			c.Parent = &s.frames[i-1].c
		}
		f := frame{id: strings.Join(ids[:i+1], "/"), act: current, c: c}
		if i < len(ids)-1 {
			// A parent's state reaches its children limited to its form's
			// fields, as the browser holds it: it is not validated.
			f.c.Data = r.limit(s, f)
		}
		if err := r.allowed(s, f); err != nil {
			return nil, err
		}
		s.frames = append(s.frames, f)
	}

	return s, nil
}

// rootAction finds the bottom action of a stack on the page, and loads the
// record it acts on.
func (r *Resource[T]) rootAction(req *web.Request, s *stack[T], id string, call wire.ActionCall) (action.Any, error) {
	if name, ok := strings.CutPrefix(id, "page."); ok {
		for _, a := range r.headerActions(s.page.kind) {
			if a.Name() != name {
				continue
			}
			if _, ok := a.(*action.RecordAction[T]); ok && s.rec == nil {
				return nil, errUnknownAction
			}
			return a, nil
		}
		return nil, errUnknownAction
	}

	if s.page.kind == ListPage {
		t := r.table()
		if a, ok := t.FindRecordAction(id); ok {
			rec, err := r.find(req, call.RecordKey)
			if err != nil {
				return nil, err
			}
			s.rec = &rec
			return a, nil
		}
		if a, ok := t.FindHeaderAction(id); ok {
			if job, ok := action.QueuedJob(a); ok && job.Kind == action.ExportJob {
				// An export runs on the table's query, which the browser
				// sends as an "all matching" selection.
				sel := call.Selection
				if sel == nil {
					sel = &wire.Selection{All: true}
				}
				if !sel.All {
					return nil, errNoSelection
				}
				s.table, s.sel = t, &wire.Selection{All: true, Query: sel.Query}
			}
			return a, nil
		}
		if a, ok := t.FindBulkAction(id); ok {
			sel := call.Selection
			if sel == nil || !sel.All && len(sel.Keys) == 0 {
				return nil, errNoSelection
			}
			s.table, s.sel = t, sel
			return a, nil
		}
		return nil, errUnknownAction
	}

	return r.formAction(s.page, id)
}

// formAction finds an action in a layout.Actions of the page's form, or of
// the view page's infolist. The form is walked with the record's saved
// state, or the create form's defaults, so an action in a hidden component
// is not found.
func (r *Resource[T]) formAction(p pageCtx[T], id string) (action.Any, error) {
	form := r.form()
	sc := schema.Context{Context: p.c, Operation: p.c.Operation, Record: recordAny(p.rec), State: schema.State{}}
	if p.kind == ViewPage {
		form = r.infolist()
		state, err := r.viewState(p.c, *p.rec, form)
		if err != nil {
			return nil, err
		}
		sc.State = state
	} else if p.rec != nil {
		state, err := r.recordState(*p.rec, form, sc)
		if err != nil {
			return nil, err
		}
		sc.State = state
	} else {
		sc.State = defaults(form, sc)
	}

	var found action.Any
	form.Walk(sc, func(placed schema.Placed) {
		h, ok := placed.Component.(action.Holder)
		if !ok || !placed.Visible || found != nil {
			return
		}
		for _, a := range h.HeldActions() {
			if schema.ChildID(placed.ID(), a.Name()) == id {
				found = a
			}
		}
	})
	if found == nil {
		return nil, errUnknownAction
	}

	return found, nil
}

// allowed checks that f's action is visible and allowed for the user.
func (r *Resource[T]) allowed(s *stack[T], f frame) error {
	switch a := f.act.(type) {
	case *action.Action:
		return a.Allowed(f.c, s.env)
	case *action.RecordAction[T]:
		if s.rec == nil {
			return errUnknownAction
		}
		return a.Allowed(f.c, s.env, s.rec)
	case *action.BulkAction[T]:
		if s.sel == nil {
			return errUnknownAction
		}
		return a.Allowed(f.c, s.env)
	}

	return errUnknownAction
}

// limit returns f's state limited to its modal form's fields.
func (r *Resource[T]) limit(s *stack[T], f frame) schema.State {
	form, sc, ok := r.modal(s, f, f.c.Data)
	if !ok {
		return schema.State{}
	}

	return schema.Dehydrate(form.Entries(sc), sc.State)
}

// modal returns f's modal form, with a context holding state, or false
// when the action has none.
func (r *Resource[T]) modal(s *stack[T], f frame, state schema.State) (*schema.Schema, schema.Context, bool) {
	form, op, ok := action.ModalSchema(f.act, s.env)
	if !ok {
		return nil, schema.Context{}, false
	}
	if state == nil {
		state = schema.State{}
	}

	return form, schema.Context{Context: f.c, Operation: op, State: state, Record: recordAny(s.rec)}, true
}

// MountAction answers POST /{panel}/-/actions/mount: the modal form of the
// action named in m, filled on the server, with the footer actions the user
// may see.
func (r *Resource[T]) MountAction(req *web.Request, m wire.MountRequest) *web.Response {
	if rr, _, res, ok := r.relationFor(req, m.PageRef, &m.ActionCall); ok {
		if res != nil {
			return res
		}
		return rr.MountAction(req, m)
	}
	s, err := r.resolve(req, m.PageRef, m.ActionCall, nil)
	if err != nil {
		return web.Fail(err)
	}
	top := s.top()
	form, sc, ok := r.modal(s, *top, nil)
	if !ok {
		return web.Fail(errUnknownAction)
	}

	if sc.Operation == schema.View && s.rec != nil {
		if infolist := r.infolist(); infolist != nil {
			// The infolist's entries carry their values, so no state is
			// sent with them.
			nodes, err := r.infolistNodes(top.c, s.rec, infolist)
			if err != nil {
				return web.Fail(err)
			}
			return web.JSON(lang.Localize(req, wire.MountResult{
				Schema:    infolist.ID(),
				Operation: string(schema.View),
				Form:      nodes,
				Data:      map[string]any{},
				Footer:    r.footerNodes(s, top),
			}))
		}
	}

	state, err := r.fill(s, *top, defaults(form, sc))
	if err != nil {
		return web.Fail(err)
	}
	sc.State = state
	nodes, err := form.Nodes(sc)
	if err != nil {
		return web.Fail(err)
	}
	patches, err := form.ItemPatches(sc)
	if err != nil {
		return web.Fail(err)
	}
	if sc.Operation == schema.View {
		// A resource without an infolist is viewed in its form, with every
		// field disabled.
		for i := range nodes {
			nodes[i].Disabled = &cond.Condition{Op: cond.OpAnd}
		}
	}

	return web.JSON(lang.Localize(req, wire.MountResult{
		Schema:    form.ID(),
		Operation: string(sc.Operation),
		Form:      nodes,
		Data:      state,
		Patches:   patches,
		Footer:    r.footerNodes(s, top),
	}))
}

// fill returns the starting state of f's modal form.
func (r *Resource[T]) fill(s *stack[T], f frame, defaults schema.State) (schema.State, error) {
	switch a := f.act.(type) {
	case *action.Action:
		return a.Fill(f.c, s.env, defaults)
	case *action.RecordAction[T]:
		return a.Fill(f.c, s.env, s.rec, defaults)
	case *action.BulkAction[T]:
		return a.Fill(f.c, defaults)
	}

	return defaults, nil
}

// footerNodes renders the footer actions of top that the user may see.
func (r *Resource[T]) footerNodes(s *stack[T], top *frame) []wire.Node {
	nodes := []wire.Node{}
	for _, child := range action.Footer(top.act) {
		c := action.NewContext(top.c, nil)
		c.Parent = &top.c
		c.Record = recordAny(s.rec)
		id := action.ChildID(top.id, child.Name())
		var (
			node wire.Node
			ok   bool
		)
		switch a := child.(type) {
		case *action.Action:
			node, ok = a.Node(c, id, s.env)
		case *action.RecordAction[T]:
			if s.rec != nil {
				node, ok = a.PageNode(c, id, s.env, *s.rec)
			}
		}
		if ok {
			nodes = append(nodes, node)
		}
	}

	return nodes
}

// RunAction answers POST /{panel}/-/actions/run, an Inertia visit (ADR-007).
// The panel has verified the page signature; this resolves and authorizes
// the stack again, applies the rate limit, validates the modal's state,
// runs the action in a transaction, and redirects back with the outcome.
func (r *Resource[T]) RunAction(req *web.Request, run wire.ActionRun) *web.Response {
	if rr, _, res, ok := r.relationFor(req, run.PageRef, &run.ActionCall); ok {
		if res != nil {
			return res
		}
		return rr.RunAction(req, run)
	}
	s, err := r.resolve(req, run.PageRef, run.ActionCall, run.Data)
	if err != nil {
		return web.Fail(err)
	}
	top := s.top()
	if action.ViewOnly(top.act) {
		return web.Fail(action.ErrNotRunnable)
	}
	if res := r.limitRate(req, top); res != nil {
		return res
	}

	if form, sc, ok := r.modal(s, *top, run.Data); ok {
		entries := form.Entries(sc)
		var rec *T
		if _, onRecord := top.act.(*action.RecordAction[T]); onRecord {
			rec = s.rec
		}
		saved, res := validate.Submit(sc, entries, "action:"+top.id, r.uniqueRules(sc, rec))
		if res != nil {
			return res
		}
		top.c.Data = saved
	}

	if job, ok := action.QueuedJob(top.act); ok {
		if s.table == nil {
			s.table = r.table()
		}
		return r.startRun(req, s, job)
	}

	switch a := top.act.(type) {
	case *action.Action:
		return r.runInTransaction(req, top, func(c action.Context) (notify.Notification, error) {
			return a.Run(c, s.env)
		})
	case *action.RecordAction[T]:
		return r.runInTransaction(req, top, func(c action.Context) (notify.Notification, error) {
			return a.Run(c, s.env, s.rec)
		})
	case *action.BulkAction[T]:
		return r.runBulkAction(req, s, a)
	}

	return web.Fail(errUnknownAction)
}

// limitRate refuses a run over the action's rate limit, per user.
func (r *Resource[T]) limitRate(req *web.Request, top *frame) *web.Response {
	n := action.RateLimit(top.act)
	if n <= 0 {
		return nil
	}
	key := "tungsten.actions:" + r.host.ID() + ":" + r.host.UserKey(req) + ":" + top.id
	_, err := rate.Attempt(req, key, rate.PerMinute(n))
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		seconds := int(tooMany.RetryAfter.Seconds() + 0.999)
		notify.FlashAction(req, wire.ActionOutcome{Action: top.id, Status: wire.OutcomeFailed},
			notify.Danger(lang.Key("actions.throttled.title")).Body(lang.Key("actions.throttled.body", lang.Args{"seconds": max(seconds, 1)})))
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// runInTransaction runs fn in a transaction, then flashes the outcome and
// redirects. A Halt or Cancel rolls back (a Halt with action.Commit keeps
// the writes); a validation error or a refusal fails the request as usual;
// any other error rolls back, is reported, and shows the failure
// notification with the modal still open.
func (r *Resource[T]) runInTransaction(req *web.Request, top *frame, fn func(c action.Context) (notify.Notification, error)) *web.Response {
	var (
		n         notify.Notification
		interrupt *action.Interrupt
	)
	err := db.Transaction(req, func(ctx context.Context) error {
		c := top.c
		c.Context = ctx
		var err error
		n, err = fn(c)
		if i, ok := action.Interrupted(err); ok {
			interrupt = i
			if i.Commit {
				return nil
			}
		}
		return err
	})

	c := top.c
	outcome := wire.ActionOutcome{Action: top.id, Status: wire.OutcomeSuccess}
	var ns []notify.Notification
	if set, ok := c.Notification(); ok {
		ns = append(ns, set)
	}
	switch {
	case interrupt != nil:
		outcome.Status = interrupt.Status
		notify.FlashAction(req, outcome, ns...)
		return web.Back()
	case err != nil && web.StatusOf(err) < http.StatusInternalServerError:
		return web.Fail(err)
	case err != nil:
		req.Report(err)
		outcome.Status = wire.OutcomeFailed
		notify.FlashAction(req, outcome, action.FailureNotification(top.act))
		return web.Back()
	}

	outcome.CancelParents = c.CancelsParents()
	notify.FlashAction(req, outcome, n)
	if url := action.SuccessRedirect(top.act, c); url != "" {
		return web.Redirect(url)
	}

	return web.Back()
}

// env lets the actions of page p reach the resource.
func (r *Resource[T]) env(p pageCtx[T]) action.Env[T] {
	return env[T]{r: r, p: p}
}

type env[T any] struct {
	r *Resource[T]
	p pageCtx[T]
}

func (e env[T]) Simple() bool { return e.r.config.Simple }

func (e env[T]) Label() lang.Text { return e.r.config.Label }

func (e env[T]) ListURL() string { return e.r.indexURL(e.p.c) }

func (e env[T]) CreateURL() string { return e.r.createURL(e.p.c) }

func (e env[T]) EditURL(rec T) string { return e.r.editURL(e.p.c, e.r.keyOf(rec)) }

func (e env[T]) ViewURL(rec T) string { return e.r.viewURL(e.p.c, e.r.keyOf(rec)) }

func (e env[T]) RecordTitle(rec T) string { return e.r.recordTitle(rec, nil) }

func (e env[T]) HasViewPage() bool { return e.r.hasViewPage() }

func (e env[T]) Infolist() *schema.Schema { return e.r.infolist() }

func (e env[T]) OnRecordPage() bool { return e.p.rec != nil }

func (e env[T]) Form() *schema.Schema { return e.r.form() }

func (e env[T]) Defaults(ctx context.Context) (schema.State, error) {
	form := e.r.form()

	return defaults(form, schema.Context{Context: ctx, Operation: schema.Create, State: schema.State{}}), nil
}

// State is the record's state for an edit or view modal, which the
// browser gets.
func (e env[T]) State(ctx context.Context, rec T) (schema.State, error) {
	form := e.r.form()
	sc := schema.Context{Context: ctx, Operation: schema.Edit, Record: &rec}
	state, err := e.r.recordState(rec, form, sc)
	if err != nil {
		return nil, err
	}

	return e.r.browserState(rec, form, sc, state), nil
}

// Create runs the create pipeline on a state the action validated and
// dehydrated with the resource's form.
func (e env[T]) Create(ctx context.Context, state schema.State) error {
	if err := e.can(ctx, Create, nil); err != nil {
		return err
	}
	var rec T

	return e.r.save(ctx, schema.Create, &rec, e.r.submissionOf(state))
}

func (e env[T]) Update(ctx context.Context, rec *T, state schema.State) error {
	if err := e.can(ctx, Update, rec); err != nil {
		return err
	}

	return e.r.save(ctx, schema.Edit, rec, e.r.submissionOf(state))
}

func (e env[T]) Delete(ctx context.Context, rec *T) error { return e.r.writer().Delete(ctx, rec) }

func (e env[T]) CanCreate(ctx context.Context) error { return e.can(ctx, Create, nil) }

func (e env[T]) CanView(ctx context.Context, rec *T) error { return e.can(ctx, View, rec) }

func (e env[T]) CanUpdate(ctx context.Context, rec *T) error { return e.can(ctx, Update, rec) }

func (e env[T]) CanDelete(ctx context.Context, rec *T) error { return e.can(ctx, Delete, rec) }

func (e env[T]) CanDeleteAny(ctx context.Context) error { return e.can(ctx, DeleteAny, nil) }

func (e env[T]) can(ctx context.Context, a Ability, rec *T) error {
	c := e.p.c
	c.Context = ctx

	return e.r.can(c, a, rec)
}

// recordAny returns rec as an action context's Record: nil, not a nil *T,
// when there is no record.
func recordAny[T any](rec *T) any {
	if rec == nil {
		return nil
	}

	return rec
}
