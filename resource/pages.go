package resource

import (
	"context"
	"fmt"
	"net/url"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// Component is the Inertia page component every panel page renders
// (ADR-011).
const Component = "tungsten/Page"

// Host is what a resource needs from the panel that holds it. The panel
// implements it.
type Host interface {
	// ID returns the panel's ID, which prefixes its route names.
	ID() string
	// Path returns the panel's URL path, such as "/admin".
	Path() string
	// Sign returns the signature of a page for the signed-in user.
	Sign(ctx context.Context, route, recordKey string, op schema.Operation) string
	// BulkLimit is the most records a bulk action that isn't chunked may
	// run on.
	BulkLimit() int
}

// Any is a resource of any record type, as a panel holds it. Its methods are
// called by the panel, not by applications.
type Any interface {
	Slug() string
	Config() Config
	Check() error
	// Register adds the resource's routes to r, a router already scoped to
	// the panel's path and route names.
	Register(h Host, r *routing.Router)
	// CanViewAny reports whether the signed-in user may see the list page.
	CanViewAny(ctx context.Context) bool
	// RunAction runs an action posted to the panel's action endpoint, after
	// the panel has verified the page signature.
	RunAction(r *web.Request, run wire.ActionRun) *web.Response
	// Eval answers a live change posted to the panel's eval endpoint, after
	// the panel has verified the page signature.
	Eval(r *web.Request, ev wire.EvalRequest) *web.Response
	// ValidateStep validates a wizard step posted to the panel's
	// validate-step endpoint, after the panel has verified the signature.
	ValidateStep(r *web.Request, st wire.StepRequest) *web.Response
}

// Register adds the resource's routes to rt.
func (r *Resource[T]) Register(h Host, rt *routing.Router) {
	r.host = h
	rs := rt.Prefix("/" + r.config.Slug).Name(r.config.Slug + ".")
	rs.Get("/", r.index).Name("index")
	rs.Get("/create", r.create).Name("create")
	rs.Post("/", r.store).Name("store")
	rs.Get("/{key}/edit", r.edit).Name("edit")
	rs.Put("/{key}", r.update).Name("update")
}

// CanViewAny reports whether the signed-in user may see the list page.
func (r *Resource[T]) CanViewAny(ctx context.Context) bool {
	return r.can(Context{Context: ctx, Panel: r.host.ID(), Page: ListPage}, ViewAny, nil) == nil
}

func (r *Resource[T]) routeName(page string) string {
	return r.host.ID() + "." + r.config.Slug + "." + page
}

func (r *Resource[T]) indexURL() string {
	return r.host.Path() + "/" + r.config.Slug
}

func (r *Resource[T]) createURL() string { return r.indexURL() + "/create" }

func (r *Resource[T]) recordURL(key string) string {
	return r.indexURL() + "/" + url.PathEscape(key)
}

func (r *Resource[T]) editURL(key string) string { return r.recordURL(key) + "/edit" }

func (r *Resource[T]) index(req *web.Request) *web.Response {
	c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
	if err := r.can(c, ViewAny, nil); err != nil {
		return web.Fail(err)
	}

	t := r.table()
	route := r.routeName("index")
	fields := r.source.Fields()
	q, state, err := r.parseTable(req, t, route)
	if err != nil {
		return web.Fail(err)
	}

	env := r.env(c)
	node, err := t.Node(table.Context{Context: req, Panel: r.host.ID()}, env)
	if err != nil {
		return web.Fail(err)
	}
	page := wire.Page{
		Kind:        string(ListPage),
		Title:       r.config.PluralLabel,
		Breadcrumbs: []wire.Crumb{{Label: r.config.PluralLabel}},
		Actions:     []wire.Node{},
		Body:        []wire.Node{node},
		Route:       route,
		Signature:   r.host.Sign(req, route, "", ""),
	}
	if r.can(c, Create, nil) == nil {
		page.Actions = append(page.Actions, wire.Node{
			ID:   "page.create",
			Type: "action",
			Props: wire.ActionProps{
				Name:  "create",
				Label: "New " + lowerFirst(r.config.Label),
				Icon:  string(icon.Plus),
				Color: string(theme.Primary),
				Kind:  "url",
				URL:   r.createURL(),
			},
		})
	}

	props := inertia.Props{
		"page": page,
		"data.tables." + t.ID(): func(ctx context.Context) (wire.TableData, error) {
			tc := table.Context{Context: ctx, Panel: r.host.ID()}
			records, err := r.source.ListFrom(ctx, t.Apply(tc, fields, q, r.source.Builder(ctx)), q)
			if err != nil {
				return wire.TableData{}, err
			}

			return t.Rows(ctx, env, r.source.Key, records, state)
		},
	}
	if t.HasTabBadges() {
		props["data.tabs."+t.ID()] = inertia.Defer(func(ctx context.Context) (map[string]int, error) {
			tc := table.Context{Context: ctx, Panel: r.host.ID()}
			return t.TabCounts(tc, func() *model.Builder[T] { return r.source.Builder(ctx) })
		}, "tabs")
	}

	return inertia.Render(Component, props)
}

// parseTable reads the table's state from the URL. A table that persists
// its state saves it in the session after it parses, and restores it when
// the URL has none; a saved state that no longer parses, say after a filter
// was removed, is dropped.
func (r *Resource[T]) parseTable(req *web.Request, t *table.Table[T], route string) (data.Query, wire.TableState, error) {
	values := req.URL.Query()
	fields := r.source.Fields()
	if !t.Persists() || !req.HasSession() {
		return t.Parse(values, fields)
	}

	key := "tungsten.tables." + route + "." + t.ID()
	if table.HasParams(values) {
		q, state, err := t.Parse(values, fields)
		if err == nil {
			req.Session().Put(key, table.Params(values).Encode())
		}
		return q, state, err
	}
	if saved, ok := req.Session().Value[string](key); ok {
		if restored, err := url.ParseQuery(saved); err == nil {
			if q, state, err := t.Parse(restored, fields); err == nil {
				return q, state, nil
			}
		}
		req.Session().Forget(key)
	}

	return t.Parse(values, fields)
}

func (r *Resource[T]) create(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Create, Panel: r.host.ID(), Page: CreatePage}
	if err := r.can(c, Create, nil); err != nil {
		return web.Fail(err)
	}

	form := r.form()
	sc := schema.Context{Context: req, Operation: schema.Create, State: schema.State{}}
	state := defaults(form, sc)
	sc.State = state
	body, err := r.formNode(form, sc, r.indexURL(), "post", "Create")
	if err != nil {
		return web.Fail(err)
	}

	route := r.routeName("create")
	page := wire.Page{
		Kind:  string(CreatePage),
		Title: "Create " + lowerFirst(r.config.Label),
		Breadcrumbs: []wire.Crumb{
			{Label: r.config.PluralLabel, URL: r.indexURL()},
			{Label: "Create"},
		},
		Actions:   []wire.Node{},
		Body:      []wire.Node{body},
		Route:     route,
		Operation: string(schema.Create),
		Signature: r.host.Sign(req, route, "", schema.Create),
	}

	return inertia.Render(Component, inertia.Props{"page": page, "data.record": state})
}

func (r *Resource[T]) store(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Create, Panel: r.host.ID(), Page: CreatePage}
	if err := r.can(c, Create, nil); err != nil {
		return web.Fail(err)
	}

	state, err := req.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	sc := schema.Context{Context: req, Operation: schema.Create, State: state}
	sub, res := r.submit(sc, nil)
	if res != nil {
		return res
	}

	var rec T
	if res := r.apply(&rec, sub); res != nil {
		return res
	}
	err = db.Transaction(req, func(ctx context.Context) error {
		return r.source.Create(ctx, &rec)
	})
	if err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, notify.Success("Created"))

	return web.Redirect(r.editURL(r.source.Key(rec)))
}

func (r *Resource[T]) edit(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Edit, Panel: r.host.ID(), Page: EditPage}
	key := req.PathValue("key")
	rec, err := r.source.Find(req, key)
	if err != nil {
		return web.Fail(err)
	}
	if err := r.can(c, Update, &rec); err != nil {
		return web.Fail(err)
	}

	form := r.form()
	sc := schema.Context{Context: req, Operation: schema.Edit, Record: &rec}
	state, err := r.recordState(rec, form, sc)
	if err != nil {
		return web.Fail(err)
	}
	sc.State = state
	body, err := r.formNode(form, sc, r.recordURL(key), "put", "Save changes")
	if err != nil {
		return web.Fail(err)
	}

	route := r.routeName("edit")
	title := r.recordTitle(rec, state)
	page := wire.Page{
		Kind:  string(EditPage),
		Title: "Edit " + title,
		Breadcrumbs: []wire.Crumb{
			{Label: r.config.PluralLabel, URL: r.indexURL()},
			{Label: title},
			{Label: "Edit"},
		},
		Actions:   []wire.Node{},
		Body:      []wire.Node{body},
		Route:     route,
		RecordKey: key,
		Operation: string(schema.Edit),
		Signature: r.host.Sign(req, route, key, schema.Edit),
	}

	return inertia.Render(Component, inertia.Props{"page": page, "data.record": state})
}

func (r *Resource[T]) update(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Edit, Panel: r.host.ID(), Page: EditPage}
	key := req.PathValue("key")
	rec, err := r.source.Find(req, key)
	if err != nil {
		return web.Fail(err)
	}
	if err := r.can(c, Update, &rec); err != nil {
		return web.Fail(err)
	}

	state, err := req.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	sc := schema.Context{Context: req, Operation: schema.Edit, State: state, Record: &rec}
	sub, res := r.submit(sc, &rec)
	if res != nil {
		return res
	}

	updated := rec
	if res := r.apply(&updated, sub); res != nil {
		return res
	}
	err = db.Transaction(req, func(ctx context.Context) error {
		return r.source.Update(ctx, &rec, r.changed(rec, updated, sub))
	})
	if err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, notify.Success("Saved"))

	return web.Redirect(r.editURL(key))
}

// RunAction runs an action from the list page's table: a record action, a
// header action or a bulk action. The panel has already checked the access
// gate and the page signature; this checks that the action exists on that
// page, loads its records through the scope, and lets the action authorize
// itself again.
func (r *Resource[T]) RunAction(req *web.Request, run wire.ActionRun) *web.Response {
	if run.Route != r.routeName("index") {
		return web.Fail(errUnknownAction)
	}
	c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
	if err := r.can(c, ViewAny, nil); err != nil {
		return web.Fail(err)
	}

	t := r.table()
	if a, ok := t.FindRecordAction(run.Action); ok {
		return r.runRecordAction(req, c, a, run)
	}
	if a, ok := t.FindHeaderAction(run.Action); ok {
		return r.runHeaderAction(req, c, a, run)
	}
	if a, ok := t.FindBulkAction(run.Action); ok {
		return r.runBulkAction(req, c, t, a, run)
	}

	return web.Fail(errUnknownAction)
}

func (r *Resource[T]) runRecordAction(req *web.Request, c Context, a *action.RecordAction[T], run wire.ActionRun) *web.Response {
	rec, err := r.source.Find(req, run.RecordKey)
	if err != nil {
		return web.Fail(err)
	}

	return r.runInTransaction(req, func(ctx context.Context) (notify.Notification, error) {
		c.Context = ctx
		return a.Run(action.NewContext(ctx, run.Data), r.env(c), &rec)
	})
}

func (r *Resource[T]) runHeaderAction(req *web.Request, c Context, a *action.Action, run wire.ActionRun) *web.Response {
	return r.runInTransaction(req, func(ctx context.Context) (notify.Notification, error) {
		c.Context = ctx
		return a.Run(action.NewContext(ctx, run.Data), r.env(c))
	})
}

func (r *Resource[T]) runInTransaction(req *web.Request, fn func(ctx context.Context) (notify.Notification, error)) *web.Response {
	var n notify.Notification
	err := db.Transaction(req, func(ctx context.Context) error {
		var err error
		n, err = fn(ctx)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, n)

	return web.Back()
}

var errUnknownAction error = &action.Error{Status: 403, Message: "This action is unavailable."}

// env lets actions reach the resource.
func (r *Resource[T]) env(c Context) action.Env[T] {
	return env[T]{r: r, c: c}
}

type env[T any] struct {
	r *Resource[T]
	c Context
}

func (e env[T]) CreateURL() string { return e.r.createURL() }

func (e env[T]) EditURL(rec T) string { return e.r.editURL(e.r.source.Key(rec)) }

func (e env[T]) Delete(ctx context.Context, rec *T) error { return e.r.source.Delete(ctx, rec) }

func (e env[T]) CanCreate(ctx context.Context) error { return e.can(ctx, Create, nil) }

func (e env[T]) CanUpdate(ctx context.Context, rec *T) error { return e.can(ctx, Update, rec) }

func (e env[T]) CanDelete(ctx context.Context, rec *T) error { return e.can(ctx, Delete, rec) }

func (e env[T]) CanDeleteAny(ctx context.Context) error { return e.can(ctx, DeleteAny, nil) }

func (e env[T]) can(ctx context.Context, a Ability, rec *T) error {
	c := e.c
	c.Context = ctx

	return e.r.can(c, a, rec)
}

func (r *Resource[T]) recordTitle(rec T, state schema.State) string {
	if r.config.RecordTitle != "" {
		raw, err := encode(rec)
		if err == nil {
			if title := schema.State(raw).String(r.config.RecordTitle); title != "" {
				return title
			}
		}
		if title := state.String(r.config.RecordTitle); title != "" {
			return title
		}
	}

	return fmt.Sprintf("#%s", r.source.Key(rec))
}

func lowerFirst(s string) string {
	for i, c := range s {
		return string(unicode.ToLower(c)) + s[i+utf8.RuneLen(c):]
	}

	return s
}
