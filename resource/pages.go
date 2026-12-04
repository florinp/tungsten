package resource

import (
	"context"
	"fmt"
	"net/url"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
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
	// Path returns the URL path of the panel's pages for ctx's request,
	// such as "/admin", or "/app/acme" in tenant acme of a panel with
	// tenancy by route.
	Path(ctx context.Context) string
	// Sign returns the signature of a page for the signed-in user.
	Sign(ctx context.Context, route, recordKey string, op schema.Operation) string
	// BulkLimit is the most records a bulk action that isn't chunked may
	// run on.
	BulkLimit() int
	// UserKey returns the signed-in user's key, for rate limits.
	UserKey(ctx context.Context) string
	// Before runs the panel's Before hook: when decided, allow answers
	// every ability without asking the resource.
	Before(ctx context.Context, a Ability) (allow, decided bool)
	// RelatedQuery returns the query of the panel's resource for the
	// record type t, within that resource's scope, or false when the
	// panel has none. Relationship fields choose from it.
	RelatedQuery(ctx context.Context, t reflect.Type) (*db.Query, bool)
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
	// MountAction answers the panel's mount endpoint with an action's
	// modal form, after the panel has verified the page signature.
	MountAction(r *web.Request, m wire.MountRequest) *web.Response
	// RunAction runs an action posted to the panel's action endpoint, after
	// the panel has verified the page signature.
	RunAction(r *web.Request, run wire.ActionRun) *web.Response
	// Eval answers a live change posted to the panel's eval endpoint, after
	// the panel has verified the page signature.
	Eval(r *web.Request, ev wire.EvalRequest) *web.Response
	// ValidateStep validates a wizard step posted to the panel's
	// validate-step endpoint, after the panel has verified the signature.
	ValidateStep(r *web.Request, st wire.StepRequest) *web.Response
	// Options answers the panel's options endpoint: the options of a
	// select that searches on the server, after the panel has verified the
	// page signature.
	Options(r *web.Request, o wire.OptionsRequest) *web.Response
	// Upload answers the panel's uploads endpoint: it stages a file for a
	// file upload field, after the panel has verified the page signature.
	Upload(r *web.Request, u wire.UploadRequest, file *web.Upload) *web.Response
	// RecordType returns the resource's record type.
	RecordType() reflect.Type
	// SelectQuery returns the query of the resource's records, within its
	// scope, selecting their key, or nil for a resource with its own
	// source.
	SelectQuery(ctx context.Context) *db.Query
	// Nodes renders the resource's form, infolist, table columns and
	// widgets without a request, for tungsten:doctor.
	Nodes(ctx context.Context) (map[string][]wire.Node, error)
	// Authorizes reports whether the definition has a Can method.
	Authorizes() bool
	// ScopeToTenant scopes the resource to the request's tenant, in a
	// panel with tenancy, or reports why it can't be.
	ScopeToTenant(foreignKey string) error
	UsedBy(panel string, tenancy bool) error
	TenantScope() string
	// HasNavigationBadge reports whether the definition has a navigation
	// badge, and NavigationBadge returns it.
	HasNavigationBadge() bool
	NavigationBadge(ctx context.Context) (Badge, bool, error)
	// Queues reports whether the resource has actions that run on the
	// queue, which report back through database notifications.
	Queues() bool
	// RunPart, FinishRun and CleanupRun run the steps of a queued action's
	// run, with ctx signed in as the user who started it.
	RunPart(ctx context.Context, run runs.Run, n int, after string) (next string, more bool, err error)
	FinishRun(ctx context.Context, run runs.Run, failed error) (notify.Notification, error)
	CleanupRun(ctx context.Context, run runs.Run) error
	// Reorder answers the panel's reorder endpoint, after the panel has
	// verified the page signature.
	Reorder(r *web.Request, rr wire.ReorderRequest) *web.Response
	// GloballySearchable reports whether the resource takes part in the
	// panel's global search, and GlobalSearch returns its results for
	// term; ok is false when the user may not list the resource.
	GloballySearchable() bool
	GlobalSearch(ctx context.Context, term string) (group wire.SearchGroup, ok bool, err error)
}

// Render renders a panel page with props, with every label given as a
// lang.Key resolved in the request's locale.
func Render(r *web.Request, page wire.Page, props inertia.Props) *web.Response {
	all := inertia.Props{"page": lang.Localize(r, page)}
	for k, v := range props {
		all[k] = v
	}

	return inertia.Render(Component, all)
}

// Register adds the resource's routes to rt.
func (r *Resource[T]) Register(h Host, rt *routing.Router) {
	r.host = h
	rs := rt.Prefix("/" + r.config.Slug).Name(r.config.Slug + ".")
	rs.Get("/", r.index).Name("index")
	if r.config.Simple {
		return
	}
	rs.Get("/create", r.create).Name("create")
	rs.Post("/", r.store).Name("store")
	rs.Get("/{key}/edit", r.edit).Name("edit")
	rs.Put("/{key}", r.update).Name("update")
	if r.hasViewPage() {
		rs.Get("/{key}", r.view).Name("view")
	}
}

// CanViewAny reports whether the signed-in user may see the list page.
func (r *Resource[T]) CanViewAny(ctx context.Context) bool {
	return r.can(Context{Context: ctx, Panel: r.host.ID(), Page: ListPage}, ViewAny, nil) == nil
}

func (r *Resource[T]) routeName(page string) string {
	return r.host.ID() + "." + r.config.Slug + "." + page
}

func (r *Resource[T]) indexURL(ctx context.Context) string {
	return r.host.Path(ctx) + "/" + r.config.Slug
}

func (r *Resource[T]) createURL(ctx context.Context) string { return r.indexURL(ctx) + "/create" }

func (r *Resource[T]) recordURL(ctx context.Context, key string) string {
	return r.indexURL(ctx) + "/" + url.PathEscape(key)
}

func (r *Resource[T]) editURL(ctx context.Context, key string) string {
	return r.recordURL(ctx, key) + "/edit"
}

// viewURL returns the URL of the record's view page, or "" when the
// resource has none.
func (r *Resource[T]) viewURL(ctx context.Context, key string) string {
	if !r.hasViewPage() {
		return ""
	}

	return r.recordURL(ctx, key)
}

func (r *Resource[T]) index(req *web.Request) *web.Response {
	c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
	if err := r.can(c, ViewAny, nil); err != nil {
		return web.Fail(err)
	}

	t := r.table()
	route := r.routeName("index")
	q, state, err := r.parseTable(req, t, route)
	if err != nil {
		return web.Fail(err)
	}

	reorderable := t.ReorderColumn() != "" && r.can(c, Reorder, nil) == nil
	if state.Reordering && !reorderable {
		return web.Fail(errReorderDenied)
	}
	p := pageCtx[T]{kind: ListPage, c: c}
	env := r.env(p)
	node, err := t.Node(table.Context{Context: req, Panel: r.host.ID()}, env)
	if err != nil {
		return web.Fail(err)
	}
	if reorderable {
		tp := node.Props.(wire.TableProps)
		tp.Reorderable = true
		node.Props = tp
	}
	page := wire.Page{
		Kind:        string(ListPage),
		Title:       string(r.config.PluralLabel),
		Breadcrumbs: []wire.Crumb{{Label: string(r.config.PluralLabel)}},
		Actions:     r.headerNodes(p),
		Body:        []wire.Node{node},
		Route:       route,
		Signature:   r.host.Sign(req, route, "", ""),
	}

	props := inertia.Props{
		"data.tables." + t.ID(): func(ctx context.Context) (wire.TableData, error) {
			return r.tableData(req, ctx, t, q, state, env)
		},
	}
	var expose []exposed[T]
	if t.ExposesToWidgets() {
		e := exposed[T]{q: q}
		if r.custom == nil {
			e.build = func(ctx context.Context) *model.Builder[T] {
				return t.Apply(table.Context{Context: ctx, Panel: r.host.ID()}, r.source.Fields(), q, r.source.Builder(ctx))
			}
		}
		expose = append(expose, e)
	}
	reloads, err := r.renderWidgets(req, p, &page, props, expose...)
	if err != nil {
		return web.Fail(err)
	}
	if t.ExposesToWidgets() && len(reloads) > 0 {
		tp := node.Props.(wire.TableProps)
		tp.Reloads = reloads
		node.Props = tp
		page.Body[0] = node
	}
	if t.HasTabBadges() && r.custom == nil {
		props["data.tabs."+t.ID()] = inertia.Defer(func(ctx context.Context) (map[string]int, error) {
			tc := table.Context{Context: ctx, Panel: r.host.ID()}
			return t.TabCounts(tc, func() *model.Builder[T] { return r.source.Builder(ctx) })
		}, "tabs")
	}

	return Render(req, page, props)
}

// tableData returns the rows of the page of records q asks for.
func (r *Resource[T]) tableData(req *web.Request, ctx context.Context, t *table.Table[T], q data.Query, state wire.TableState, env action.Env[T]) (wire.TableData, error) {
	var records data.Page[T]
	var err error
	tc := table.Context{Context: ctx, Panel: r.host.ID()}
	matching := func() *model.Builder[T] { return t.Apply(tc, r.source.Fields(), q, r.source.Builder(ctx)) }
	if r.custom != nil {
		records, err = r.custom.List(ctx, q)
	} else {
		records, err = r.source.ListFrom(ctx, matching(), q)
	}
	if err != nil {
		return wire.TableData{}, err
	}
	rows, err := t.Rows(ctx, env, r.keyOf, records, state)
	if err != nil {
		return wire.TableData{}, err
	}
	if r.custom != nil {
		err = t.AddSourceExtras(ctx, r.custom, r.source.Fields(), q, records, &rows)
	} else {
		err = t.AddModelExtras(ctx, r.source, matching, records, &rows)
	}

	return lang.Localize(req, rows), err
}

// parseTable reads the table's state from the URL. A table that persists
// its state saves it in the session after it parses, and restores it when
// the URL has none; a saved state that no longer parses, say after a filter
// was removed, is dropped.
func (r *Resource[T]) parseTable(req *web.Request, t *table.Table[T], route string) (data.Query, wire.TableState, error) {
	values := req.URL.Query()
	fields := r.source.Fields()
	if !t.Persists() || !req.HasSession() {
		return t.Parse(req, values, fields)
	}

	key := "tungsten.tables." + route + "." + t.ID()
	if table.HasParams(values) {
		q, state, err := t.Parse(req, values, fields)
		if err == nil {
			req.Session().Put(key, table.Params(values).Encode())
		}
		return q, state, err
	}
	if saved, ok := req.Session().Value[string](key); ok {
		if restored, err := url.ParseQuery(saved); err == nil {
			if q, state, err := t.Parse(req, restored, fields); err == nil {
				return q, state, nil
			}
		}
		req.Session().Forget(key)
	}

	return t.Parse(req, values, fields)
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
	body, err := r.formNode(form, sc, r.indexURL(req), "post", lang.Key("resources.create.submit"))
	if err != nil {
		return web.Fail(err)
	}

	route := r.routeName("create")
	page := wire.Page{
		Kind:  string(CreatePage),
		Title: string(lang.Key("resources.create.title", lang.Args{"label": lang.Lower(r.config.Label)})),
		Breadcrumbs: []wire.Crumb{
			{Label: string(r.config.PluralLabel), URL: r.indexURL(req)},
			{Label: string(lang.Key("resources.breadcrumbs.create"))},
		},
		Actions:   r.headerNodes(pageCtx[T]{kind: CreatePage, c: c}),
		Body:      []wire.Node{body},
		Route:     route,
		Operation: string(schema.Create),
		Signature: r.host.Sign(req, route, "", schema.Create),
	}

	return Render(req, page, inertia.Props{"data.record": state})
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
	if err := r.save(req, schema.Create, &rec, sub); err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, notify.Success(lang.Key("notifications.created")).Body(lang.Text(r.recordTitle(rec, nil))))

	return web.Redirect(r.editURL(req, r.keyOf(rec)))
}

func (r *Resource[T]) edit(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Edit, Panel: r.host.ID(), Page: EditPage}
	key := req.PathValue("key")
	rec, err := r.find(req, key)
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
	body, err := r.formNode(form, sc, r.recordURL(req, key), "put", lang.Key("resources.edit.submit"))
	if err != nil {
		return web.Fail(err)
	}

	route := r.routeName("edit")
	title := r.recordTitle(rec, state)
	page := wire.Page{
		Kind:  string(EditPage),
		Title: string(lang.Key("resources.edit.title", lang.Args{"title": title})),
		Breadcrumbs: []wire.Crumb{
			{Label: string(r.config.PluralLabel), URL: r.indexURL(req)},
			{Label: title},
			{Label: string(lang.Key("resources.breadcrumbs.edit"))},
		},
		Actions:   r.headerNodes(pageCtx[T]{kind: EditPage, c: c, rec: &rec}),
		Body:      []wire.Node{body},
		Route:     route,
		RecordKey: key,
		Operation: string(schema.Edit),
		Signature: r.host.Sign(req, route, key, schema.Edit),
	}
	relations, props, err := r.relationTabs(req, &rec, false)
	if err != nil {
		return web.Fail(err)
	}
	page.Relations = relations
	if _, err := r.renderWidgets(req, pageCtx[T]{kind: EditPage, c: c, rec: &rec}, &page, props); err != nil {
		return web.Fail(err)
	}
	props["data.record"] = r.browserState(rec, form, sc, state)

	return Render(req, page, props)
}

// view renders the record's view page: its infolist, with the relation
// managers under it, read-only.
func (r *Resource[T]) view(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.View, Panel: r.host.ID(), Page: ViewPage}
	key := req.PathValue("key")
	rec, err := r.find(req, key)
	if err != nil {
		return web.Fail(err)
	}
	if err := r.can(c, View, &rec); err != nil {
		return web.Fail(err)
	}

	infolist := r.infolist()
	nodes, err := r.infolistNodes(req, &rec, infolist)
	if err != nil {
		return web.Fail(err)
	}

	route := r.routeName("view")
	title := r.recordTitle(rec, nil)
	p := pageCtx[T]{kind: ViewPage, c: c, rec: &rec}
	page := wire.Page{
		Kind:  string(ViewPage),
		Title: string(lang.Key("resources.view.title", lang.Args{"title": title})),
		Breadcrumbs: []wire.Crumb{
			{Label: string(r.config.PluralLabel), URL: r.indexURL(req)},
			{Label: title},
			{Label: string(lang.Key("resources.breadcrumbs.view"))},
		},
		Actions:   r.headerNodes(p),
		Body:      []wire.Node{{ID: infolist.ID(), Type: "infolist", Children: nodes}},
		Route:     route,
		RecordKey: key,
		Operation: string(schema.View),
		Signature: r.host.Sign(req, route, key, schema.View),
	}
	relations, props, err := r.relationTabs(req, &rec, true)
	if err != nil {
		return web.Fail(err)
	}
	page.Relations = relations
	if _, err := r.renderWidgets(req, p, &page, props); err != nil {
		return web.Fail(err)
	}

	return Render(req, page, props)
}

func (r *Resource[T]) update(req *web.Request) *web.Response {
	c := Context{Context: req, Operation: schema.Edit, Panel: r.host.ID(), Page: EditPage}
	key := req.PathValue("key")
	rec, err := r.find(req, key)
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

	if err := r.save(req, schema.Edit, &rec, sub); err != nil {
		return web.Fail(err)
	}

	notify.Flash(req, notify.Success(lang.Key("notifications.saved")).Body(lang.Text(r.recordTitle(rec, nil))))

	return web.Redirect(r.editURL(req, key))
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

	return fmt.Sprintf("#%s", r.keyOf(rec))
}
