// Package resource turns a model type into a set of admin pages: a list, a
// create form and an edit form (subsystems/resources-and-pages.md).
package resource

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
)

// Definition is what a developer writes for a resource: its form and table.
// Other behaviour is added by implementing the optional interfaces below.
type Definition[T any] interface {
	Form(s *schema.Schema) *schema.Schema
	Table(t *table.Table[T]) *table.Table[T]
}

// Configurer sets a resource's configuration. Configure runs once, in New.
type Configurer interface {
	Configure(c *Config)
}

// Authorizer decides whether the signed-in user may do a to rec. rec is nil
// for ViewAny and Create. Return nil to allow, or an error such as
// auth.Deny("") to refuse with 403.
type Authorizer[T any] interface {
	Can(c Context, a Ability, rec *T) error
}

// Scoper narrows every query the resource makes: the list, and the lookup of
// a record by key for pages and actions.
type Scoper[T any] interface {
	Query(c context.Context, q *model.Builder[T]) *model.Builder[T]
}

// WithHeaderActions sets the actions in each page's header, replacing the
// defaults: Create on the list page, none on the create page, Delete on the
// edit page (with View first when there is a view page), and Edit on the
// view page. Record actions are allowed on the edit and view pages only,
// where they act on the page's record. Their IDs are "page.<name>".
type WithHeaderActions[T any] interface {
	HeaderActions(page PageKind, a *action.Factory[T]) []action.Any
}

// WithSource gives a resource a data source other than the model's table,
// such as an HTTP API or a data.Slice (ADR-006). The record type still
// needs a key field (ID, or a field tagged db:",pk") and JSON names. The
// list's sorts, searches, filters and tabs reach the source as a
// validated data.Query; a source that implements data.Capabilities is
// checked against the table at startup. Relationships, relation managers,
// Unique fields, tab badges and table Query callbacks need a model, so a
// resource with its own source refuses them at startup.
type WithSource[T any] interface {
	Source() data.Source[T]
}

// Ability is an operation a user may be allowed to do (ADR-010).
type Ability string

const (
	ViewAny   Ability = "viewAny"
	View      Ability = "view"
	Create    Ability = "create"
	Update    Ability = "update"
	Delete    Ability = "delete"
	DeleteAny Ability = "deleteAny"
	// Reorder lets the user drag a reorderable table's rows into a new
	// order (table.Reorderable).
	Reorder Ability = "reorder"
)

// PageKind names the kind of page a request is for.
type PageKind string

const (
	ListPage   PageKind = "resource.list"
	CreatePage PageKind = "resource.create"
	EditPage   PageKind = "resource.edit"
	ViewPage   PageKind = "resource.view"
)

// Context is what resource callbacks receive. It embeds the request's
// context, so model, auth and service helpers accept it directly.
type Context struct {
	context.Context
	Operation schema.Operation
	Panel     string
	Page      PageKind
}

// Config is a resource's configuration. Every field has a default derived
// from the model type's name.
type Config struct {
	// Slug is the URL segment, such as "posts". The default is the
	// kebab-case plural of the type name.
	Slug string
	// Label is the singular name, such as "Post".
	Label lang.Text
	// PluralLabel is the plural name, such as "Posts".
	PluralLabel lang.Text
	// RecordTitle is the state key whose value titles a record, such as
	// "title". The default titles records by key, as "#42".
	RecordTitle string
	Navigation  Nav
	// Simple resources have a list page only: records are created, edited
	// and viewed in modals over it.
	Simple bool
	// Tenancy says how records belong to a tenant in a panel with tenancy:
	// by the panel's foreign key by default, TenantColumn, TenantVia or
	// TenantNone.
	Tenancy Tenancy
	// GlobalSearch lists the state keys the panel's global search looks
	// in, such as "title" or "author.name"; empty leaves the resource out
	// of it. It needs RecordTitle.
	GlobalSearch []string
	// GlobalSearchLimit is the most results the resource adds to the
	// global search; the default is 5.
	GlobalSearchLimit int
}

// Nav places the resource in the panel's navigation.
type Nav struct {
	// Group is the label of the navigation group; empty means ungrouped.
	Group lang.Text
	Icon  icon.Icon
	// Sort orders items within their group, lowest first.
	Sort int
	// Label overrides the item's label, which defaults to PluralLabel.
	Label lang.Text
	// Hidden leaves the resource out of the navigation.
	Hidden bool
}

// Resource is a Definition wrapped with its configuration and data source.
type Resource[T any] struct {
	def    Definition[T]
	config Config
	source *data.Models[T]
	// custom is the definition's own source, when it has one; source
	// then serves only the field map.
	custom data.Source[T]
	host   Host
	err    error
	// relation is set on a relation manager's resource.
	relation *relationLink[T]
	// tenant is set in a panel with tenancy.
	tenant *data.TenantRule
	// tenantPanels records, by panel ID, whether each panel that uses
	// the resource has tenancy.
	tenantPanels map[string]bool
}

// New wraps def as a resource. Configuration mistakes are reported when the
// panel registers it, so startup fails with every problem listed.
func New[T any](def Definition[T]) *Resource[T] {
	name := reflect.TypeFor[T]().Name()
	words := splitWords(name)
	label := sentence(words)
	r := &Resource[T]{
		def: def,
		config: Config{
			Slug:        strings.ToLower(strings.Join(append(words[:len(words)-1:len(words)-1], plural(words[len(words)-1])), "-")),
			Label:       lang.Text(label),
			PluralLabel: lang.Text(plural(label)),
		},
	}
	if c, ok := def.(Configurer); ok {
		c.Configure(&r.config)
	}

	var scope func(ctx context.Context, q *model.Builder[T]) *model.Builder[T]
	if s, ok := def.(Scoper[T]); ok {
		scope = s.Query
	}
	r.source, r.err = data.NewModels[T](scope)
	if ws, ok := def.(WithSource[T]); ok {
		r.custom = ws.Source()
	}

	return r
}

// find returns the record with key, through the resource's source.
func (r *Resource[T]) find(ctx context.Context, key string) (T, error) {
	if r.custom != nil {
		return r.custom.Find(ctx, key)
	}

	return r.source.Find(ctx, key)
}

// keyOf returns rec's key as text.
func (r *Resource[T]) keyOf(rec T) string {
	if r.custom != nil {
		return r.custom.Key(rec)
	}

	return r.source.Key(rec)
}

// writer returns the source that creates, updates and deletes records.
func (r *Resource[T]) writer() data.Source[T] {
	if r.custom != nil {
		return r.custom
	}

	return r.source
}

// checkSource reports what a resource with its own source declares that
// needs a model, or that the source says it does not support.
func (r *Resource[T]) checkSource() []error {
	if r.custom == nil {
		return nil
	}
	var errs []error
	if w, ok := r.def.(WithRelations); ok && len(w.Relations()) > 0 {
		errs = append(errs, fmt.Errorf("resource %s: relation managers need a model, but the resource has its own source", r.config.Slug))
	}
	sc := schema.Context{Context: context.Background()}
	for _, f := range r.form().Fields() {
		info := f.FieldInfo(sc)
		if rf, ok := f.(schema.Related); ok && rf.Related() {
			errs = append(errs, fmt.Errorf("resource %s: field %q is a relationship, which needs a model", r.config.Slug, info.Name))
		}
		if info.Unique {
			errs = append(errs, fmt.Errorf("resource %s: field %q is Unique, which needs a model; check it in the source's Create and Update", r.config.Slug, info.Name))
		}
	}
	t := r.table()
	if t.HasTabBadges() {
		errs = append(errs, fmt.Errorf("resource %s: tab badges count with a model query, but the resource has its own source", r.config.Slug))
	}
	if t.HasQuery() {
		errs = append(errs, fmt.Errorf("resource %s: the table's tab and filter Query callbacks need a model; the source gets their IDs and states in data.Query", r.config.Slug))
	}
	if _, ok := r.custom.(data.Summarizer); !ok && t.HasSummaries() {
		errs = append(errs, fmt.Errorf("resource %s: the table has summaries, but its source does not implement data.Summarizer", r.config.Slug))
	}
	if _, ok := r.custom.(data.Reorderer); !ok && t.ReorderColumn() != "" {
		errs = append(errs, fmt.Errorf("resource %s: the table is reorderable, but its source does not implement data.Reorderer", r.config.Slug))
	}
	if c, ok := r.custom.(data.Capabilities); ok {
		for _, m := range c.Capabilities().Missing(t.Requires()) {
			errs = append(errs, fmt.Errorf("resource %s: the table declares the %s, which its source does not support", r.config.Slug, m))
		}
	}

	return errs
}

// Slug returns the resource's URL segment.
func (r *Resource[T]) Slug() string { return r.config.Slug }

// Config returns the resource's configuration.
func (r *Resource[T]) Config() Config { return r.config }

// Check reports mistakes in the resource's definition: a reserved slug, or
// form fields and table columns that the model does not have.
func (r *Resource[T]) Check() error {
	if r.err != nil {
		return fmt.Errorf("resource %s: %w", r.config.Slug, r.err)
	}

	var errs []error
	if r.config.Slug == "" || r.config.Slug == "-" || strings.ContainsAny(r.config.Slug, "/{}") {
		errs = append(errs, fmt.Errorf("resource %s: the slug %q is reserved or invalid", reflect.TypeFor[T](), r.config.Slug))
	}
	fields := r.source.Fields()
	form := r.form()
	sc := schema.Context{Context: context.Background()}
	if err := r.bindRelations(form); err != nil {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	for _, f := range form.Fields() {
		info := f.FieldInfo(sc)
		if rf, ok := f.(schema.Related); info.Virtual || ok && rf.Related() {
			continue
		}
		if _, ok := fields.Field(info.Name); !ok {
			errs = append(errs, fmt.Errorf("resource %s: form field %q is not a field of %s", r.config.Slug, info.Name, fields.Type()))
		}
	}
	if err := form.Check(); err != nil {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	if err := r.table().Check(fields); err != nil {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	errs = append(errs, r.checkGlobalSearch()...)
	if r.relation != nil && r.table().ReorderColumn() != "" {
		errs = append(errs, fmt.Errorf("resource %s: a relation manager's table can't be reorderable yet", r.config.Slug))
	}
	for _, kind := range []PageKind{ListPage, CreatePage, EditPage, ViewPage} {
		names := map[string]bool{}
		for _, a := range r.headerActions(kind) {
			switch a.(type) {
			case *action.Action:
			case *action.RecordAction[T]:
				if kind != EditPage && kind != ViewPage {
					errs = append(errs, fmt.Errorf("resource %s: header action %q of the %s page acts on a record, which only the edit and view pages have", r.config.Slug, a.Name(), kind))
				}
			default:
				errs = append(errs, fmt.Errorf("resource %s: header action %q of the %s page must be an *action.Action or an *action.RecordAction[%s]", r.config.Slug, a.Name(), kind, fields.Type()))
			}
			if names[a.Name()] {
				errs = append(errs, fmt.Errorf("resource %s: the %s page has two header actions named %q", r.config.Slug, kind, a.Name()))
			}
			names[a.Name()] = true
			if err := action.Check(a); err != nil {
				errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
			}
		}
	}
	if err := r.checkRelations(); err != nil {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	if err := r.checkInfolist(); err != nil {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	errs = append(errs, r.checkSource()...)
	for _, err := range r.checkQueued() {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	if err := r.checkWidgets(); err != nil {
		errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
	}
	form.Walk(schema.Context{Context: context.Background(), State: schema.State{}}, func(p schema.Placed) {
		if h, ok := p.Component.(action.Holder); ok {
			for _, a := range h.HeldActions() {
				if err := action.Check(a); err != nil {
					errs = append(errs, fmt.Errorf("resource %s: %w", r.config.Slug, err))
				}
			}
		}
	})

	return errors.Join(errs...)
}

// form builds the resource's form. Definitions are built per request, so
// their callbacks can close over anything.
func (r *Resource[T]) form() *schema.Schema {
	form := r.def.Form(schema.New("form"))
	// Check reports binding mistakes at startup.
	_ = r.bindRelations(form)

	return form
}

func (r *Resource[T]) table() *table.Table[T] {
	if r.relation != nil {
		t := r.def.Table(table.New[T](r.relation.name))
		r.relation.defaults(t)
		if r.relation.readOnly {
			t.ReadOnly()
		}
		return t
	}

	return r.def.Table(table.New[T]("main"))
}

// headerActions returns the actions in the header of a page of kind.
func (r *Resource[T]) headerActions(kind PageKind) []action.Any {
	if r.relation != nil {
		return nil
	}
	f := &action.Factory[T]{}
	if h, ok := r.def.(WithHeaderActions[T]); ok {
		return h.HeaderActions(kind, f)
	}
	switch kind {
	case ListPage:
		return []action.Any{f.CreateAction()}
	case EditPage:
		// Delete comes first, so View ends the row where Edit was on the
		// view page: a second click on Edit doesn't land on Delete.
		if r.hasViewPage() {
			return []action.Any{f.DeleteAction(), f.ViewAction()}
		}
		return []action.Any{f.DeleteAction()}
	case ViewPage:
		return []action.Any{f.EditAction()}
	}

	return nil
}

// can asks the panel's Before hook, then the definition's Authorizer, if
// any, whether the user may do a. It is the one place resources authorize.
func (r *Resource[T]) can(c Context, a Ability, rec *T) error {
	if r.host != nil {
		if allow, decided := r.host.Before(c, a); decided {
			if allow {
				return nil
			}
			return auth.Deny("")
		}
	}
	if authorizer, ok := r.def.(Authorizer[T]); ok {
		return authorizer.Can(c, a, rec)
	}

	return nil
}

// Authorizes reports whether the definition has a Can method.
func (r *Resource[T]) Authorizes() bool {
	_, ok := r.def.(Authorizer[T])

	return ok
}

// NavigationBadge returns the resource's navigation badge, if its
// definition has one.
func (r *Resource[T]) NavigationBadge(ctx context.Context) (Badge, bool, error) {
	b, ok := r.def.(WithNavigationBadge)
	if !ok {
		return Badge{}, false, nil
	}
	badge, err := b.NavigationBadge(ctx)

	return badge, ok, err
}

// HasNavigationBadge reports whether the definition has a navigation badge.
func (r *Resource[T]) HasNavigationBadge() bool {
	_, ok := r.def.(WithNavigationBadge)

	return ok
}

// WithNavigationBadge is implemented by definitions that show a badge
// beside their navigation item, such as a count of new records. The badge
// loads after the page, so a slow count does not hold it up. An empty
// Text hides the badge.
type WithNavigationBadge interface {
	NavigationBadge(ctx context.Context) (Badge, error)
}

// Badge is a navigation badge.
type Badge struct {
	Text    string
	Color   theme.Color
	Tooltip string
}

func splitWords(name string) []string {
	var words []string
	start := 0
	runes := []rune(name)
	for i := 1; i < len(runes); i++ {
		if unicode.IsUpper(runes[i]) && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}
	if len(runes) > 0 {
		words = append(words, string(runes[start:]))
	}
	if len(words) == 0 {
		return []string{"record"}
	}
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}

	return words
}

func sentence(words []string) string {
	s := strings.Join(words, " ")

	return strings.ToUpper(s[:1]) + s[1:]
}

// plural returns the English plural of a word or phrase, by its last word.
func plural(s string) string {
	lower := strings.ToLower(s)
	switch {
	case strings.HasSuffix(lower, "y") && len(lower) > 1 && !strings.ContainsRune("aeiou", rune(lower[len(lower)-2])):
		return s[:len(s)-1] + "ies"
	case strings.HasSuffix(lower, "s"), strings.HasSuffix(lower, "x"), strings.HasSuffix(lower, "ch"), strings.HasSuffix(lower, "sh"):
		return s + "es"
	}

	return s + "s"
}
