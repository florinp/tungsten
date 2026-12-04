package form

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// searchLimit is the most options the options endpoint returns at once.
const searchLimit = 50

// preloadLimit is the most options a relationship field ships in its node.
const preloadLimit = 1000

var (
	errUnbound       = errors.New("form: the relationship field is not bound; only resource forms bind relationship fields")
	errNotSearchable = errors.New("form: the field's options are not searched on the server")
)

// relationship binds a select or checkbox list to a relationship of the
// record type (ADR-006 §5): its options are the related records, titled
// by one of their fields.
type relationship struct {
	relName  string
	relTitle string
	// direct is set by OptionsQuery: the options come from a query rather
	// than a relationship.
	direct bool
	modify func(ctx context.Context, q *db.Query) *db.Query
	b      *schema.RelationBinding
	// keyColumn and titleColumn are qualified with the related table.
	keyColumn, titleColumn string
}

func (r *relationship) on() bool { return r.relName != "" || r.direct }

// RelationName returns the relationship's name.
func (r *relationship) RelationName() string { return r.relName }

// bind checks the binding is of one of kinds and that the title is a field
// of the related model.
func (r *relationship) bind(b schema.RelationBinding, field string, kinds ...data.RelationKind) error {
	if !slices.Contains(kinds, b.Relation.Kind) {
		return fmt.Errorf("form: field %q: relationship %q is a %s, but the field needs a %s", field, r.relName, b.Relation.Kind, kindList(kinds))
	}
	title, ok := b.Related.Field(r.relTitle)
	if !ok {
		return fmt.Errorf("form: field %q: %s has no field with JSON name %q to title the options", field, b.Related.Type(), r.relTitle)
	}
	key := b.Related.Key().Column
	if b.Relation.Kind == data.BelongsTo {
		owner, err := b.Relation.OwnerKey()
		if err != nil {
			return err
		}
		key = owner
	}
	r.b = &b
	r.keyColumn = b.Related.Column(key)
	r.titleColumn = b.Related.Column(title.Column)

	return nil
}

func kindList(kinds []data.RelationKind) string {
	names := make([]string, len(kinds))
	for i, k := range kinds {
		names[i] = string(k)
	}

	return strings.Join(names, " or ")
}

// query returns the related records the field may choose from.
func (r *relationship) query(ctx context.Context) (*db.Query, error) {
	if r.b == nil {
		return nil, errUnbound
	}
	q := r.b.Query(ctx)
	if r.modify != nil {
		// In parentheses, so an OrWhere can't widen the related
		// resource's or the tenant's scope.
		q = q.Scope(func(q *db.Query) *db.Query { return r.modify(ctx, q) })
	}

	return q, nil
}

type optionRow struct {
	Value string  `db:"value"`
	Label *string `db:"label"`
}

func (r *relationship) rows(ctx context.Context, narrow func(q *db.Query) *db.Query, limit int) ([]Option, bool, error) {
	q, err := r.query(ctx)
	if err != nil {
		return nil, false, err
	}
	q = q.Reselect(r.keyColumn+" as value", r.titleColumn+" as label")
	if narrow != nil {
		q = narrow(q)
	}
	if limit > 0 {
		q = q.Limit(limit + 1)
	}
	found, err := q.OrderBy(r.titleColumn).OrderBy(r.keyColumn).Get[optionRow](ctx)
	if err != nil {
		return nil, false, fmt.Errorf("form: loading the options of relationship %q: %w", r.relName, err)
	}
	more := limit > 0 && len(found) > limit
	if more {
		found = found[:limit]
	}
	options := make([]Option, len(found))
	for i, row := range found {
		label := row.Value
		if row.Label != nil {
			label = *row.Label
		}
		options[i] = Option{Value: row.Value, Label: lang.Text(label)}
	}

	return options, more, nil
}

// all returns every option, up to preloadLimit.
func (r *relationship) all(ctx context.Context) ([]Option, error) {
	options, _, err := r.rows(ctx, nil, preloadLimit)

	return options, err
}

// search returns the options whose title contains search.
func (r *relationship) search(ctx context.Context, search string) (wire.OptionsResult, error) {
	search = strings.TrimSpace(search)
	options, more, err := r.rows(ctx, func(q *db.Query) *db.Query {
		if search == "" {
			return q
		}
		sql, args := data.LikeSQL(db.From(ctx).Dialect(), r.titleColumn, data.LikePattern(search, data.Contains), false)
		return q.WhereRaw(sql, args...)
	}, searchLimit)
	if err != nil {
		return wire.OptionsResult{}, err
	}

	return wire.OptionsResult{Options: wireOptions(options), HasMore: more}, nil
}

// chosen returns the options of keys that the field may choose.
func (r *relationship) chosen(ctx context.Context, keys []string) ([]Option, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	options, _, err := r.rows(ctx, func(q *db.Query) *db.Query {
		return q.WhereIn(r.keyColumn, keys)
	}, 0)

	return options, err
}

// existsRule returns the rule that each submitted key is one the field may
// choose: the related records are read again with the submitted keys.
func (r *relationship) existsRule() validation.Rule { return relationRule{r} }

type relationRule struct{ r *relationship }

func (rr relationRule) Validate(ctx context.Context, f validation.Field) error {
	keys := keysOf(f.Value)
	options, err := rr.r.chosen(ctx, keys)
	if err != nil {
		return err
	}

	return rule.In(optionValues(options)...).Validate(ctx, f)
}

// keysOf returns a value, or each value of a list, as text.
func keysOf(value any) []string {
	var keys []string
	add := func(v any) {
		if k := keyText(v); k != "" {
			keys = append(keys, k)
		}
	}
	if list, ok := value.([]any); ok {
		for _, v := range list {
			add(v)
		}
		return keys
	}
	add(value)

	return keys
}

// keyText returns a key from the JSON state as text: numbers without an
// exponent, so 12 is "12".
func keyText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprint(x)
	}

	return fmt.Sprint(v)
}

// parseKeys converts keys sent as text to the related key's type.
func (r *relationship) parseKeys(keys []string) []any {
	field := r.b.Related.Key()
	if r.b.Relation.Kind == data.BelongsTo {
		owner, _ := r.b.Relation.OwnerKey()
		if f, ok := r.b.Related.FieldByColumn(owner); ok {
			field = f
		}
	}
	out := make([]any, 0, len(keys))
	for _, k := range keys {
		if v, ok := data.ParseKey(field, k); ok {
			out = append(out, v)
		}
	}

	return out
}

// loadKeys returns the keys of c.Record's records in a belongs_to_many
// relationship, as text.
func loadKeys(c schema.Context, r *relationship) (any, error) {
	if r.b == nil || r.b.LoadKeys == nil {
		return nil, errUnbound
	}
	if c.Record == nil {
		return []any{}, nil
	}
	keys, err := r.b.LoadKeys(c, c.Record)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(keys))
	for i, k := range keys {
		out[i] = k
	}

	return out, nil
}

// syncKeys makes c.Record's records in a belongs_to_many relationship
// those with the keys in value.
func syncKeys(c schema.Context, r *relationship, value any) error {
	if r.b == nil || r.b.SyncKeys == nil {
		return errUnbound
	}

	return r.b.SyncKeys(c, c.Record, r.parseKeys(keysOf(value)))
}
