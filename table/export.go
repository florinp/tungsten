package table

import (
	"context"
	"fmt"
	"slices"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/internal/csvfile"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
)

// ExportColumn is one column of a CSV export.
type ExportColumn[T any] struct {
	// Name is the column's key, and the name of the table column it
	// formats like when Value is nil.
	Name string
	// Label is the column's header; the default is the table column's.
	Label lang.Text
	// Value formats a record for the column. When nil, the column has the
	// text of the table column of the same name.
	Value func(rec T) string
}

// Exporter writes a table's records as CSV rows. Export actions carry one;
// the resource reads it to run the export's jobs.
type Exporter[T any] struct {
	t    *Table[T]
	cols []ExportColumn[T]
}

// ExportAction returns a header action that exports the records the table
// shows, under its current search, filters, tab and sort, to a CSV file.
// The user picks the columns in a modal. Jobs write the file a chunk at a
// time, and a database notification links the download when it is ready,
// so the panel needs DatabaseNotifications. With no columns, the export
// has the table's columns.
func (t *Table[T]) ExportAction(columns ...ExportColumn[T]) *action.Action {
	a := action.New("export").
		Label(lang.Key("actions.export.label")).
		Icon(icon.Download).
		Color(theme.Gray).
		ModalHeading(lang.Key("actions.export.heading")).
		ModalSubmitLabel(lang.Key("actions.export.submit"))
	e := &Exporter[T]{t: t, cols: columns}
	action.NewQueued(a, &action.Job{Kind: action.ExportJob, Export: e}, e.schema)

	return a
}

// ExportBulkAction returns a bulk action that exports the selected
// records to a CSV file, as ExportAction does.
func (t *Table[T]) ExportBulkAction(columns ...ExportColumn[T]) *action.BulkAction[T] {
	a := t.BulkAction("export").
		Label(lang.Key("actions.export.label")).
		Icon(icon.Download).
		Color(theme.Gray).
		ModalHeading(lang.Key("actions.export-bulk.heading")).
		ModalSubmitLabel(lang.Key("actions.export.submit")).
		KeepSelection()
	e := &Exporter[T]{t: t, cols: columns}
	action.NewQueued(a, &action.Job{Kind: action.ExportJob, Export: e}, e.schema)

	return a
}

// ExporterOf returns the exporter of an export action.
func ExporterOf[T any](job *action.Job) (*Exporter[T], bool) {
	e, ok := job.Export.(*Exporter[T])

	return e, ok
}

// Columns returns the export's columns: those given to the action, or the
// table's.
func (e *Exporter[T]) Columns() []ExportColumn[T] {
	if len(e.cols) > 0 {
		return e.cols
	}
	cols := make([]ExportColumn[T], len(e.t.columns))
	for i, c := range e.t.columns {
		cols[i] = ExportColumn[T]{Name: c.Name()}
	}

	return cols
}

func (e *Exporter[T]) label(c ExportColumn[T]) lang.Text {
	if c.Label != "" {
		return c.Label
	}
	if col, ok := e.t.column(c.Name); ok {
		return lang.Text(col.common().props().Label)
	}

	return lang.Text(schema.Headline(c.Name))
}

// schema is the export modal: which columns to write.
func (e *Exporter[T]) schema(action.PageEnv) []schema.Component {
	cols := e.Columns()
	options := make([]form.Option, len(cols))
	all := make([]any, len(cols))
	for i, c := range cols {
		options[i] = form.Option{Value: c.Name, Label: e.label(c)}
		all[i] = c.Name
	}

	return []schema.Component{
		form.CheckboxList("columns").
			Label(lang.Key("actions.export.columns")).
			Options(options...).
			Default(all).
			Columns(2).
			Required(),
	}
}

// Header returns the CSV header of the columns named names, in the
// export's order. Unknown names are left out.
func (e *Exporter[T]) Header(ctx context.Context, names []string) []string {
	var header []string
	for _, c := range e.Columns() {
		if slices.Contains(names, c.Name) {
			header = append(header, e.label(c).Resolve(ctx))
		}
	}

	return header
}

// Write writes recs as CSV rows of the columns named names to w.
func (e *Exporter[T]) Write(ctx context.Context, w *csvfile.Writer, names []string, recs []T) error {
	var cols []ExportColumn[T]
	for _, c := range e.Columns() {
		if slices.Contains(names, c.Name) {
			cols = append(cols, c)
		}
	}
	row := make([]string, len(cols))
	for _, rec := range recs {
		var raw map[string]any
		for i, c := range cols {
			if c.Value != nil {
				row[i] = c.Value(rec)
				continue
			}
			col, ok := e.t.column(c.Name)
			if !ok {
				row[i] = ""
				continue
			}
			if raw == nil {
				var err error
				if raw, err = encode(rec); err != nil {
					return err
				}
			}
			row[i] = lang.Resolve(ctx, col.Cell(ctx, rec, raw).Text)
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// check reports export columns that name no table column and have no
// Value.
func (e *Exporter[T]) check(name string) error {
	for _, c := range e.cols {
		if _, ok := e.t.column(c.Name); !ok && c.Value == nil {
			return fmt.Errorf("action %q: export column %q is no column of the table and has no Value", name, c.Name)
		}
	}

	return nil
}

// ImportAction returns a header action that creates records from the
// rows of a CSV file. The user uploads the file and maps its columns to
// the resource form's fields, or to columns; each row is then validated
// with the form's rules and saved through the create pipeline by queued
// jobs. Rows that fail go to a CSV file of failed rows, which the
// completion notification links. The panel needs DatabaseNotifications.
func (t *Table[T]) ImportAction(columns ...action.ImportColumn) *action.Action {
	a := action.New("import").
		Label(lang.Key("actions.import.label")).
		Icon(icon.Upload).
		Color(theme.Gray).
		ModalHeading(lang.Key("actions.import.heading")).
		ModalSubmitLabel(lang.Key("actions.import.submit"))
	job := &action.Job{Kind: action.ImportJob, Import: columns}
	action.NewQueued(a, job, func(env action.PageEnv) []schema.Component {
		return importSchema(job, env)
	})

	return a
}

// QueuedActions returns the table's header and bulk actions that run on
// the queue.
func (t *Table[T]) QueuedActions() []action.Any {
	var out []action.Any
	for _, a := range t.headerActions {
		if _, ok := action.QueuedJob(a); ok {
			out = append(out, a)
		}
	}
	for _, a := range t.bulkActions {
		if _, ok := action.QueuedJob(a); ok {
			out = append(out, a)
		}
	}

	return out
}
