package resource

import (
	"context"
	"fmt"
	"net/url"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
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
	rs.Delete("/{key}", r.destroy).Name("destroy")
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
	q, state, err := t.Query(req.URL.Query(), r.source.Fields())
	if err != nil {
		return web.Fail(err)
	}

	route := r.routeName("index")
	page := wire.Page{
		Kind:        string(ListPage),
		Title:       r.config.PluralLabel,
		Breadcrumbs: []wire.Crumb{{Label: r.config.PluralLabel}},
		Actions:     []wire.Node{},
		Body:        []wire.Node{t.Node()},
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

	env := r.env(c)

	return inertia.Render(Component, inertia.Props{
		"page": page,
		"data.tables.main": func(ctx context.Context) (wire.TableData, error) {
			records, err := r.source.List(ctx, q)
			if err != nil {
				return wire.TableData{}, err
			}

			return t.Rows(ctx, env, r.source.Key, records, state)
		},
	})
}

func (r *Resource[T]) create(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Create, Panel: r.host.ID(), Page: CreatePage}
	if err := r.can(c, Create, nil); err != nil {
		return web.Fail(err)
	}

	form := r.form()
	sc := schema.Context{Context: req, Operation: schema.Create, State: schema.State{}}
	state := schema.State{}
	for _, f := range form.Fields() {
		info := f.FieldInfo(sc)
		state[info.Name] = info.Default
	}
	sc.State = state

	route := r.routeName("create")
	page := wire.Page{
		Kind:  string(CreatePage),
		Title: "Create " + lowerFirst(r.config.Label),
		Breadcrumbs: []wire.Crumb{
			{Label: r.config.PluralLabel, URL: r.indexURL()},
			{Label: "Create"},
		},
		Actions:   []wire.Node{},
		Body:      []wire.Node{r.formNode(form, sc, r.indexURL(), "post", "Create")},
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
	infos := r.fieldInfos(sc)
	if res := r.validate(req, infos, state); res != nil {
		return res
	}

	var rec T
	if res := r.apply(&rec, infos, state); res != nil {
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
	state, err := r.recordState(rec, r.fieldInfos(sc))
	if err != nil {
		return web.Fail(err)
	}
	sc.State = state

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
		Body:      []wire.Node{r.formNode(form, sc, r.recordURL(key), "put", "Save changes")},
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
	infos := r.fieldInfos(sc)
	if res := r.validate(req, infos, state); res != nil {
		return res
	}

	updated := rec
	if res := r.apply(&updated, infos, state); res != nil {
		return res
	}
	err = db.Transaction(req, func(ctx context.Context) error {
		return r.source.Update(ctx, &rec, r.changed(rec, updated, infos))
	})
	if err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, notify.Success("Saved"))

	return web.Redirect(r.editURL(key))
}

func (r *Resource[T]) destroy(req *web.Request) *web.Response {
	c := Context{Context: req, Panel: r.host.ID(), Page: EditPage}
	rec, err := r.source.Find(req, req.PathValue("key"))
	if err != nil {
		return web.Fail(err)
	}
	if err := r.can(c, Delete, &rec); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(req, func(ctx context.Context) error {
		return r.source.Delete(ctx, &rec)
	})
	if err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, notify.Success("Deleted"))

	return web.Redirect(r.indexURL())
}

// RunAction runs a record action from the list page's table. The panel has
// already checked the access gate and the page signature; this checks that
// the action exists on that page, loads the record through the scope, and
// lets the action authorize itself again.
func (r *Resource[T]) RunAction(req *web.Request, run wire.ActionRun) *web.Response {
	if run.Route != r.routeName("index") {
		return web.Fail(errUnknownAction)
	}
	c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
	if err := r.can(c, ViewAny, nil); err != nil {
		return web.Fail(err)
	}

	a, ok := r.table().RecordAction(run.Action)
	if !ok {
		return web.Fail(errUnknownAction)
	}
	rec, err := r.source.Find(req, run.RecordKey)
	if err != nil {
		return web.Fail(err)
	}

	var n notify.Notification
	err = db.Transaction(req, func(ctx context.Context) error {
		c.Context = ctx
		var err error
		n, err = a.Run(action.NewContext(ctx, run.Data), r.env(c), &rec)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, n)

	return web.Back()
}

var errUnknownAction error = &action.Error{Status: 403, Message: "This action is unavailable."}

// env lets record actions reach the resource.
func (r *Resource[T]) env(c Context) action.Env[T] {
	return env[T]{r: r, c: c}
}

type env[T any] struct {
	r *Resource[T]
	c Context
}

func (e env[T]) EditURL(rec T) string { return e.r.editURL(e.r.source.Key(rec)) }

func (e env[T]) Delete(ctx context.Context, rec *T) error { return e.r.source.Delete(ctx, rec) }

func (e env[T]) CanUpdate(ctx context.Context, rec *T) error {
	c := e.c
	c.Context = ctx

	return e.r.can(c, Update, rec)
}

func (e env[T]) CanDelete(ctx context.Context, rec *T) error {
	c := e.c
	c.Context = ctx

	return e.r.can(c, Delete, rec)
}

func (r *Resource[T]) formNode(form *schema.Schema, sc schema.Context, actionURL, method, submit string) wire.Node {
	return wire.Node{
		ID:   form.ID(),
		Type: "form",
		Props: wire.FormProps{
			Action:      actionURL,
			Method:      method,
			SubmitLabel: submit,
			CancelURL:   r.indexURL(),
		},
		Children: form.Nodes(sc),
	}
}

func (r *Resource[T]) fieldInfos(sc schema.Context) []schema.FieldInfo {
	fields := r.form().Fields()
	infos := make([]schema.FieldInfo, len(fields))
	for i, f := range fields {
		infos[i] = f.FieldInfo(sc)
	}

	return infos
}

// validate returns a failed response listing every invalid field, or nil.
func (r *Resource[T]) validate(ctx context.Context, infos []schema.FieldInfo, state map[string]any) *web.Response {
	fields := make([]validate.Field, len(infos))
	for i, info := range infos {
		fields[i] = validate.Field{Path: info.Name, Label: info.Label, Rules: info.Rules}
	}
	errs, err := validate.Validate(ctx, fields, state)
	if err != nil {
		return web.Fail(err)
	}
	if len(errs) > 0 {
		return web.InvalidErrors(errs)
	}

	return nil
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
