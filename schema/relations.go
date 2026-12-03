package schema

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/wire"
)

// RelationField is a field whose options or value come through a
// relationship of the record type, such as a select of a post's author
// (ADR-006 §5). The resource binds it before it renders, validates or
// saves the form, and startup fails when the binding does.
type RelationField interface {
	Field
	// RelationName returns the relationship's name, such as "author".
	RelationName() string
	// BindRelation binds the field to the relationship as the record type
	// declares it. It reports a field that doesn't fit the relationship.
	BindRelation(b RelationBinding) error
}

// RelationBinding is what the resource binds a relationship field to.
type RelationBinding struct {
	Relation *data.Relation
	// Owner is the record type's field map.
	Owner *data.FieldMap
	// Related is the related model's field map.
	Related *data.FieldMap
	// Query returns the related records a field may choose from: those the
	// panel's resource for the related type lists, within its scope, or
	// every row of the related table. Its columns are qualified with the
	// related table.
	Query func(ctx context.Context) *db.Query
	// LoadKeys returns the keys of the records rec, a pointer to the
	// record, has through a belongs_to_many relationship.
	LoadKeys func(ctx context.Context, rec any) ([]string, error)
	// SyncKeys makes the records rec has through a belongs_to_many
	// relationship exactly those with keys.
	SyncKeys func(ctx context.Context, rec any, keys []any) error
}

// Related is a field whose value lives in a relationship rather than in a
// column of the record, such as a list of tag keys or a repeater of
// comments, when Related reports true. Such a field loads its own state,
// and is saved after the record, in the same transaction.
type Related interface {
	Field
	Related() bool
	// LoadState returns the field's state for c.Record.
	LoadState(c Context) (any, error)
	// SaveState saves the field's validated value for c.Record, which has
	// been created or updated, in the save's transaction.
	SaveState(c Context, value any) error
}

// Formatter is a field that changes its column's value before the form
// shows it, such as a select that shows keys as text.
type Formatter interface {
	FormatState(c Context, value any) (any, error)
}

// Dehydrator is a field that changes its validated value before it is
// written to its column, such as a file upload that moves its staged files
// and saves their paths. It runs inside the save's transaction.
type Dehydrator interface {
	DehydrateState(c Context, value any) (any, error)
}

// OptionSearcher is a field whose options the browser searches on the
// server, through the panel's options endpoint.
type OptionSearcher interface {
	Field
	SearchOptions(c Context, search string) (wire.OptionsResult, error)
}

// Uploader is a field that stages files through the panel's uploads
// endpoint before the form is saved (ADR-015). id is the field's node ID.
type Uploader interface {
	Field
	StageUpload(c Context, id string, f *web.Upload) (wire.UploadedFile, error)
}

// Template visits every component of the schema once, in tree order, with
// the item templates of repeaters rather than their items.
func (s *Schema) Template(visit func(c Component, at Location)) {
	walkTemplate(s.root(), s.components, visit)
}
