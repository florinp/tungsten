package widget

import (
	"context"
	"errors"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

// TableWidget is a table of records, such as the latest posts, with the
// table's columns, search, filters, sorting and pages.
type TableWidget[T any] struct {
	Base[*TableWidget[T]]
	def    func(t *table.Table[T]) *table.Table[T]
	source *data.Models[T]
	err    error
	query  func(c Context, q *model.Builder[T]) *model.Builder[T]
}

// Table returns a widget with ID id showing the table def defines, such as
// the latest posts. It spans every column. Its records are all of T's
// unless Query narrows them. Table widgets take no actions: link rows to
// their pages with a column's URL.
func Table[T any](id string, def func(t *table.Table[T]) *table.Table[T]) *TableWidget[T] {
	w := &TableWidget[T]{def: def}
	w.Base = newBase(w, id, Full)
	w.source, w.err = data.NewModels[T](nil)

	return w
}

// Query narrows or orders the records, such as to the posts of the past
// week.
func (w *TableWidget[T]) Query(fn func(c Context, q *model.Builder[T]) *model.Builder[T]) *TableWidget[T] {
	w.query = fn

	return w
}

func (w *TableWidget[T]) check() error {
	if w.err != nil {
		return w.err
	}
	if w.def == nil {
		return errors.New("a table widget needs a table")
	}
	t := w.def(table.New[T](w.s.id))
	record, header, bulk := t.DeclaredActions()
	if record || header || bulk {
		return errors.New("a table widget can't have actions; link rows to their pages with a column's URL")
	}

	return t.Check(w.source.Fields())
}

func (w *TableWidget[T]) render(c Context, query url.Values, s *settings) (wire.Node, inertia.Props, error) {
	if w.err != nil {
		return wire.Node{}, nil, w.err
	}
	t := w.def(table.New[T](s.id))
	prefix := s.id + "_"
	t.SetParamPrefix(prefix)
	fields := w.source.Fields()
	q, state, err := t.Parse(c, table.Unprefixed(query, prefix), fields)
	if err != nil {
		return wire.Node{}, nil, err
	}
	// The table has no actions, so it needs no action environment.
	var env action.Env[T]
	tableNode, err := t.Node(table.Context{Context: c, Panel: c.Panel}, env)
	if err != nil {
		return wire.Node{}, nil, err
	}
	if s.poll > 0 {
		props := tableNode.Props.(wire.TableProps)
		props.PollMS = int(s.poll.Milliseconds())
		tableNode.Props = props
	}
	node := s.node("widget.table", wire.TableWidgetProps{WidgetProps: s.props()})
	node.Children = []wire.Node{tableNode}
	rows := s.data(func(ctx context.Context) (any, error) {
		wc := c.with(ctx)
		matching := func() *model.Builder[T] {
			b := t.Apply(table.Context{Context: ctx, Panel: c.Panel}, fields, q, w.source.Builder(ctx))
			if w.query != nil {
				b = w.query(wc, b)
			}
			return b
		}
		records, err := w.source.ListFrom(ctx, matching(), q)
		if err != nil {
			return nil, err
		}
		data, err := t.Rows(ctx, env, w.source.Key, records, state)
		if err != nil {
			return nil, err
		}
		if err := t.AddModelExtras(ctx, w.source, matching, records, &data); err != nil {
			return nil, err
		}
		return lang.Localize(ctx, data), nil
	})

	return node, inertia.Props{"data.tables." + t.ID(): rows}, nil
}
