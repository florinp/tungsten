package resource

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// Abilities of relation managers (ADR-010). A relation definition's Can
// method is asked for them, with the related record for Detach and
// Dissociate.
const (
	Attach     Ability = "attach"
	Detach     Ability = "detach"
	Associate  Ability = "associate"
	Dissociate Ability = "dissociate"
)

// Relation is a relation manager: a table of the records of one of a
// record's relationships, shown in a tab under the record's edit form
// (ADR-006 §5). Make one with Manage.
type Relation interface {
	Name() string
}

// WithRelations lists a resource's relation managers.
type WithRelations interface {
	Relations() []Relation
}

// RelationDefinition is what a developer writes for a relation manager:
// the form that creates and edits the related records, in modals, and the
// table that lists them. A definition may also implement Authorizer[R],
// asked for every ability including Attach, Detach, Associate and
// Dissociate; Scoper[R], to narrow the related records; and
// RelationConfigurer.
type RelationDefinition[R any] interface {
	Form(s *schema.Schema) *schema.Schema
	Table(t *table.Table[R]) *table.Table[R]
}

// RelationConfig is a relation manager's configuration.
type RelationConfig struct {
	// Label is the tab's label; the default is the relationship's name in
	// words, such as "Comments".
	Label lang.Text
	// RecordLabel is the singular name of a related record, such as
	// "Comment", for modal headings.
	RecordLabel lang.Text
	// RecordTitle is the related records' field that titles them in the
	// Attach and Associate selects. The default is "name", else "title",
	// else the key.
	RecordTitle string
}

// RelationConfigurer sets a relation manager's configuration.
type RelationConfigurer interface {
	ConfigureRelation(c *RelationConfig)
}

// Manage returns the relation manager of the relationship named relation,
// of T's records, which holds R records. The relationship must be a
// has_many or belongs_to_many one. Both types are given because Go cannot
// infer them from def.
//
// When the definition's table declares no actions of a kind, it gets the
// defaults for the relationship: for has_many, Create and Associate in
// the header, Edit, Dissociate and Delete on rows, and Dissociate and
// Delete in bulk; for belongs_to_many, Create and Attach, Edit and
// Detach, and Detach. Associate and Dissociate need a nullable foreign
// key, so they are left out when it isn't one.
func Manage[T, R any](relation string, def RelationDefinition[R]) Relation {
	return &managed[T, R]{name: relation, def: def}
}

type managed[T, R any] struct {
	name string
	def  RelationDefinition[R]
}

func (m *managed[T, R]) Name() string { return m.name }

// manager is a relation manager of T's records, whatever it holds.
type manager[T any] interface {
	Relation
	// resourceFor binds the manager to rec. A read-only manager, on a view
	// page, has no actions that change records.
	resourceFor(owner *Resource[T], rec *T, readOnly bool) (relationResource, error)
}

// relationResource is a relation manager bound to one owner record: a
// simple resource over the related records, whose endpoints the owner's
// resource hands requests for its actions to.
type relationResource interface {
	Check() error
	MountAction(r *web.Request, m wire.MountRequest) *web.Response
	RunAction(r *web.Request, run wire.ActionRun) *web.Response
	Eval(r *web.Request, ev wire.EvalRequest) *web.Response
	ValidateStep(r *web.Request, st wire.StepRequest) *web.Response
	Options(r *web.Request, o wire.OptionsRequest) *web.Response
	Upload(r *web.Request, u wire.UploadRequest, file *web.Upload) *web.Response
	relationTab(req *web.Request) (wire.RelationTab, inertia.Props, error)
}

// relationLink makes a resource a relation manager's.
type relationLink[R any] struct {
	name  string
	label lang.Text
	// create saves a new record through the relationship.
	create func(ctx context.Context, rec *R) error
	// defaults adds the relationship's default actions to the table.
	defaults func(t *table.Table[R])
	// readOnly drops the actions that change records, on view pages.
	readOnly bool
}

var errRelationHidden = errors.New("resource: the user may not see the relation manager")

func (m *managed[T, R]) resourceFor(owner *Resource[T], rec *T, readOnly bool) (relationResource, error) {
	rel, ok := owner.source.Fields().Relation(m.name)
	if !ok {
		return nil, fmt.Errorf("relation manager %q: %s has no relationship %q", m.name, owner.source.Fields().Type(), m.name)
	}
	if rel.Kind != data.HasMany && rel.Kind != data.BelongsToMany {
		return nil, fmt.Errorf("relation manager %q: the relationship is a %s; relation managers need a has_many or belongs_to_many one", m.name, rel.Kind)
	}
	if rel.Related != reflect.TypeFor[R]() {
		return nil, fmt.Errorf("relation manager %q: the relationship holds %s, not %s", m.name, rel.Related, reflect.TypeFor[R]())
	}
	if m.name == "main" {
		return nil, errors.New(`relation manager "main": the name is reserved for the list page's table`)
	}

	scope := func(ctx context.Context, _ *model.Builder[R]) *model.Builder[R] {
		b := model.Related[R, T](rec, m.name)
		if s, ok := m.def.(Scoper[R]); ok {
			// In parentheses, so an OrWhere can't reach other owners'
			// records.
			b = b.Scope(func(b *model.Builder[R]) *model.Builder[R] { return s.Query(ctx, b) })
		}
		return b
	}
	source, err := data.NewModels[R](scope)
	if err != nil {
		return nil, fmt.Errorf("relation manager %q: %w", m.name, err)
	}

	rc := RelationConfig{
		Label:       lang.Text(schema.Headline(m.name)),
		RecordLabel: lang.Text(sentence(splitWords(reflect.TypeFor[R]().Name()))),
	}
	for _, field := range []string{"name", "title"} {
		if _, ok := source.Fields().Field(field); ok {
			rc.RecordTitle = field
			break
		}
	}
	if c, ok := m.def.(RelationConfigurer); ok {
		c.ConfigureRelation(&rc)
	}
	if rc.RecordTitle == "" {
		rc.RecordTitle = source.Fields().Key().JSON
	}

	inner := &Resource[R]{
		def: m.def,
		config: Config{
			Slug:        owner.config.Slug,
			Label:       rc.RecordLabel,
			PluralLabel: rc.Label,
			RecordTitle: rc.RecordTitle,
			Simple:      true,
		},
		source: source,
		host:   owner.host,
	}
	ra := &relationActions[T, R]{owner: owner, rec: rec, rel: rel, inner: inner, title: rc.RecordTitle}
	inner.relation = &relationLink[R]{
		name:  m.name,
		label: rc.Label,
		create: func(ctx context.Context, created *R) error {
			if err := source.FillTenant(ctx, created); err != nil {
				return err
			}
			return model.CreateRelated(ctx, rec, created, m.name)
		},
		defaults: ra.add,
		readOnly: readOnly,
	}

	return inner, nil
}

// relationTab renders the relation manager's tab: its table, with the rows
// in a deferred prop.
func (r *Resource[T]) relationTab(req *web.Request) (wire.RelationTab, inertia.Props, error) {
	c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
	if err := r.can(c, ViewAny, nil); err != nil {
		return wire.RelationTab{}, nil, errRelationHidden
	}

	t := r.table()
	prefix := r.relation.name + "_"
	t.SetParamPrefix(prefix)
	fields := r.source.Fields()
	q, state, err := t.Parse(req, table.Unprefixed(req.URL.Query(), prefix), fields)
	if err != nil {
		return wire.RelationTab{}, nil, err
	}
	env := r.env(pageCtx[T]{kind: ListPage, c: c})
	node, err := t.Node(table.Context{Context: req, Panel: r.host.ID()}, env)
	if err != nil {
		return wire.RelationTab{}, nil, err
	}
	props := inertia.Props{
		"data.tables." + t.ID(): inertia.Defer(func(ctx context.Context) (wire.TableData, error) {
			return r.tableData(req, ctx, t, q, state, env)
		}, "relations"),
	}

	return wire.RelationTab{Name: r.relation.name, Label: string(r.relation.label), Table: node}, props, nil
}

// relationTabs renders the relation managers of rec's edit or view page
// that the user may see; on the view page they are read-only.
func (r *Resource[T]) relationTabs(req *web.Request, rec *T, readOnly bool) ([]wire.RelationTab, inertia.Props, error) {
	props := inertia.Props{}
	w, ok := r.def.(WithRelations)
	if !ok {
		return nil, props, nil
	}
	var tabs []wire.RelationTab
	for _, rel := range w.Relations() {
		m, ok := rel.(manager[T])
		if !ok {
			continue
		}
		rr, err := m.resourceFor(r, rec, readOnly)
		if err != nil {
			return nil, nil, err
		}
		tab, p, err := rr.relationTab(req)
		if errors.Is(err, errRelationHidden) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		tabs = append(tabs, tab)
		for k, v := range p {
			props[k] = v
		}
	}

	return tabs, props, nil
}

// checkRelations reports mistakes in the resource's relation managers.
func (r *Resource[T]) checkRelations() error {
	w, ok := r.def.(WithRelations)
	if !ok {
		return nil
	}
	var errs []error
	names := map[string]bool{}
	for _, rel := range w.Relations() {
		m, ok := rel.(manager[T])
		if !ok {
			errs = append(errs, fmt.Errorf("relation manager %q is not for %s records; make it with resource.Manage[%s, ...]", rel.Name(), reflect.TypeFor[T](), reflect.TypeFor[T]().Name()))
			continue
		}
		if names[rel.Name()] {
			errs = append(errs, fmt.Errorf("two relation managers are named %q", rel.Name()))
		}
		names[rel.Name()] = true
		rr, err := m.resourceFor(r, new(T), false)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := rr.Check(); err != nil {
			errs = append(errs, fmt.Errorf("relation manager %q: %w", rel.Name(), err))
		}
	}

	return errors.Join(errs...)
}

// relationFor returns the relation manager, bound to the edit page's
// record, that a request for the action call names, after authorizing the
// page as opening it would. ok is false when the call is not for a
// relation manager.
func (r *Resource[T]) relationFor(req *web.Request, ref wire.PageRef, call *wire.ActionCall) (rr relationResource, rec *T, res *web.Response, ok bool) {
	if call == nil {
		return nil, nil, nil, false
	}
	w, isOwner := r.def.(WithRelations)
	if !isOwner {
		return nil, nil, nil, false
	}
	var m manager[T]
	for _, rel := range w.Relations() {
		if strings.HasPrefix(call.Action, "table."+rel.Name()+".") {
			m, _ = rel.(manager[T])
		}
	}
	if m == nil {
		return nil, nil, nil, false
	}
	p, err := r.pageFor(req, ref)
	if err != nil {
		return nil, nil, web.Fail(err), true
	}
	if p.kind != EditPage && p.kind != ViewPage {
		return nil, nil, web.Fail(errUnknownAction), true
	}
	rr, err = m.resourceFor(r, p.rec, p.kind == ViewPage)
	if err != nil {
		return nil, nil, web.Fail(err), true
	}

	return rr, p.rec, nil, true
}

// relationActions builds a relation manager's default actions.
type relationActions[T, R any] struct {
	owner *Resource[T]
	rec   *T
	rel   *data.Relation
	inner *Resource[R]
	// title is the related records' field that titles them in selects.
	title string
}

// add adds the default actions the table doesn't declare. View comes first
// in the rows when the relation manager has an infolist.
func (ra *relationActions[T, R]) add(t *table.Table[R]) {
	record, header, bulk := t.DeclaredActions()
	var view []*action.RecordAction[R]
	if _, ok := ra.inner.def.(WithInfolist); ok {
		view = append(view, t.ViewAction())
	}
	nullable := false
	if fk, ok := ra.related().FieldByColumn(ra.rel.ForeignKey()); ok {
		nullable = fk.Nullable()
	}
	switch ra.rel.Kind {
	case data.HasMany:
		if !header {
			actions := []*action.Action{t.CreateAction()}
			if nullable {
				actions = append(actions, ra.associate(t))
			}
			t.HeaderActions(actions...)
		}
		if !record {
			actions := append(view, t.EditAction())
			if nullable {
				actions = append(actions, ra.dissociate(t))
			}
			t.RecordActions(append(actions, t.DeleteAction())...)
		}
		if !bulk {
			var actions []*action.BulkAction[R]
			if nullable {
				actions = append(actions, ra.dissociateBulk(t))
			}
			t.BulkActions(append(actions, t.DeleteBulkAction())...)
		}
	case data.BelongsToMany:
		if !header {
			t.HeaderActions(t.CreateAction(), ra.attach(t))
		}
		if !record {
			t.RecordActions(append(view, t.EditAction(), ra.detach(t))...)
		}
		if !bulk {
			t.BulkActions(ra.detachBulk(t))
		}
	}
}

func (ra *relationActions[T, R]) related() *data.FieldMap { return ra.inner.source.Fields() }

func (ra *relationActions[T, R]) can(ctx context.Context, a Ability, rec *R) error {
	return ra.inner.can(Context{Context: ctx, Panel: ra.inner.host.ID(), Page: ListPage}, a, rec)
}

// candidates returns the related records the panel lets the user pick,
// without those exclude matches.
func (ra *relationActions[T, R]) candidates(exclude func(q *db.Query) *db.Query) func(ctx context.Context) *db.Query {
	related := ra.related()
	return func(ctx context.Context) *db.Query {
		q, ok := ra.owner.host.RelatedQuery(ctx, ra.rel.Related)
		if !ok {
			q = data.ScopeTenantQuery(ctx, related, db.Table(related.Table()).Select(related.Column(related.Key().Column)))
		}
		return exclude(q)
	}
}

// picker is the select of an Attach or Associate modal.
func (ra *relationActions[T, R]) picker(query func(ctx context.Context) *db.Query) *form.SelectField {
	related := ra.related()
	title, ok := related.Field(ra.title)
	if !ok {
		title = related.Key()
	}

	return form.Select("records").
		Label(ra.inner.config.PluralLabel).
		Multiple().
		Searchable().
		Required().
		OptionsQuery(query, related.Column(related.Key().Column), related.Column(title.Column))
}

// pickedKeys returns the keys the picker sent, in the key's type.
func (ra *relationActions[T, R]) pickedKeys(c action.Context) []any {
	key := ra.related().Key()
	var out []any
	list, _ := c.Data["records"].([]any)
	for _, v := range list {
		if k, ok := data.ParseKey(key, fmt.Sprint(v)); ok {
			out = append(out, k)
		}
	}

	return out
}

func (ra *relationActions[T, R]) ownerValue() any {
	value, _ := ra.rel.LocalValue(ra.rec)

	return value
}

func (ra *relationActions[T, R]) attach(t *table.Table[R]) *action.Action {
	related := ra.related()
	join, parent, child := ra.rel.JoinTable()
	query := ra.candidates(func(q *db.Query) *db.Query {
		return q.WhereNotIn(related.Column(related.Key().Column),
			db.Table(join).Select(join+"."+child).Where(join+"."+parent, "=", ra.ownerValue()))
	})

	return t.PageAction("attach").
		Label(lang.Key("actions.attach.label")).
		Icon(icon.Link).
		Color(theme.Gray).
		ModalHeading(lang.Key("actions.attach.heading", lang.Args{"label": lang.Lower(ra.inner.config.Label)})).
		ModalSubmitLabel(lang.Key("actions.attach.submit")).
		Schema(ra.picker(query)).
		Authorize(func(c action.Context) error { return ra.can(c, Attach, nil) }).
		Handle(func(c action.Context) error {
			return model.AttachTo(c, ra.rec, ra.rel.Name, ra.pickedKeys(c)...)
		})
}

func (ra *relationActions[T, R]) detach(t *table.Table[R]) *action.RecordAction[R] {
	key := ra.related().Key()

	return t.Action("detach").
		Label(lang.Key("actions.detach.label")).
		Icon(icon.Unlink).
		Color(theme.Gray).
		RequiresConfirmation().
		ModalDescription(lang.Key("actions.detach.description")).
		ModalSubmitLabel(lang.Key("actions.detach.submit")).
		Authorize(func(c action.Context, rec *R) error { return ra.can(c, Detach, rec) }).
		Handle(func(c action.Context, rec *R) error {
			_, err := model.DetachFrom(c, ra.rec, ra.rel.Name, reflect.ValueOf(rec).Elem().FieldByIndex(key.Index).Interface())
			return err
		})
}

func (ra *relationActions[T, R]) detachBulk(t *table.Table[R]) *action.BulkAction[R] {
	key := ra.related().Key()

	return t.BulkAction("detach").
		Label(lang.Key("actions.detach-bulk.label")).
		Icon(icon.Unlink).
		Color(theme.Gray).
		RequiresConfirmation().
		ModalDescription(lang.Key("actions.detach.description")).
		ModalSubmitLabel(lang.Key("actions.detach.submit")).
		Authorize(func(c action.Context) error { return ra.can(c, Detach, nil) }).
		Handle(func(c action.Context, recs []R) error {
			keys := make([]any, len(recs))
			for i := range recs {
				keys[i] = reflect.ValueOf(recs[i]).FieldByIndex(key.Index).Interface()
			}
			_, err := model.DetachFrom(c, ra.rec, ra.rel.Name, keys...)
			return err
		})
}

func (ra *relationActions[T, R]) associate(t *table.Table[R]) *action.Action {
	related := ra.related()
	fk := related.Column(ra.rel.ForeignKey())
	query := ra.candidates(func(q *db.Query) *db.Query {
		return q.WhereNotIn(related.Column(related.Key().Column),
			db.Table(related.Table()).Select(related.Column(related.Key().Column)).Where(fk, "=", ra.ownerValue()))
	})

	return t.PageAction("associate").
		Label(lang.Key("actions.associate.label")).
		Icon(icon.Link).
		Color(theme.Gray).
		ModalHeading(lang.Key("actions.associate.heading", lang.Args{"label": lang.Lower(ra.inner.config.Label)})).
		ModalSubmitLabel(lang.Key("actions.associate.submit")).
		Schema(ra.picker(query)).
		Authorize(func(c action.Context) error { return ra.can(c, Associate, nil) }).
		Handle(func(c action.Context) error {
			recs, err := data.ScopeTenant(c, model.Query[R]()).WhereIn(related.Key().Column, ra.pickedKeys(c)).Get(c)
			if err != nil {
				return err
			}
			for i := range recs {
				if err := model.Update(c, &recs[i], db.Values{ra.rel.ForeignKey(): ra.ownerValue()}); err != nil {
					return err
				}
			}
			return nil
		})
}

func (ra *relationActions[T, R]) dissociate(t *table.Table[R]) *action.RecordAction[R] {
	return t.Action("dissociate").
		Label(lang.Key("actions.dissociate.label")).
		Icon(icon.Unlink).
		Color(theme.Gray).
		RequiresConfirmation().
		ModalDescription(lang.Key("actions.dissociate.description")).
		ModalSubmitLabel(lang.Key("actions.dissociate.submit")).
		Authorize(func(c action.Context, rec *R) error { return ra.can(c, Dissociate, rec) }).
		Handle(func(c action.Context, rec *R) error {
			return model.Update(c, rec, db.Values{ra.rel.ForeignKey(): nil})
		})
}

func (ra *relationActions[T, R]) dissociateBulk(t *table.Table[R]) *action.BulkAction[R] {
	return t.BulkAction("dissociate").
		Label(lang.Key("actions.dissociate-bulk.label")).
		Icon(icon.Unlink).
		Color(theme.Gray).
		RequiresConfirmation().
		ModalDescription(lang.Key("actions.dissociate.description")).
		ModalSubmitLabel(lang.Key("actions.dissociate.submit")).
		Authorize(func(c action.Context) error { return ra.can(c, Dissociate, nil) }).
		Handle(func(c action.Context, recs []R) error {
			for i := range recs {
				if err := model.Update(c, &recs[i], db.Values{ra.rel.ForeignKey(): nil}); err != nil {
					return err
				}
			}
			return nil
		})
}
