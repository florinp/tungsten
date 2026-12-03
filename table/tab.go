package table

import (
	"go.laravel.com/model"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Tab returns a tab named id. Set the table's tabs with Tabs; the first is
// the default, and the browser selects another with ?tab=<id>.
func (t *Table[T]) Tab(id string, label lang.Text) *Tab[T] {
	return &Tab[T]{id: id, label: label}
}

// Tab is a preset view of a table, shown above it: a query narrowing the
// records, such as "Drafts".
type Tab[T any] struct {
	id    string
	label lang.Text
	icon  icon.Icon
	query func(c Context, q *model.Builder[T]) *model.Builder[T]
	badge bool
}

// Query sets how the tab narrows the records. A tab without a query shows
// every record.
func (tb *Tab[T]) Query(fn func(c Context, q *model.Builder[T]) *model.Builder[T]) *Tab[T] {
	tb.query = fn

	return tb
}

// CountBadge shows how many records the tab holds. The counts load after
// the page, as a deferred prop.
func (tb *Tab[T]) CountBadge() *Tab[T] {
	tb.badge = true

	return tb
}

// Icon sets the tab's icon.
func (tb *Tab[T]) Icon(i icon.Icon) *Tab[T] {
	tb.icon = i

	return tb
}

func (tb *Tab[T]) wire() wire.TableTab {
	return wire.TableTab{ID: tb.id, Label: string(tb.label), Icon: string(tb.icon), Badge: tb.badge}
}
