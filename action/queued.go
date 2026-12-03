package action

import (
	"context"
	"strings"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
)

// JobKind is what a queued action does.
type JobKind string

const (
	// ExportJob writes the selected records to a CSV file.
	ExportJob JobKind = "export"
	// ImportJob creates records from the rows of a CSV file.
	ImportJob JobKind = "import"
	// BulkJob runs a bulk action's Handle on the queue, a chunk at a time.
	BulkJob JobKind = "bulk"
)

// Default chunk sizes: the records or rows each queued job handles.
const (
	DefaultExportChunk = 1000
	DefaultImportChunk = 500
	DefaultBulkChunk   = 500
)

// Job describes an action that runs on the queue as a job batch, and
// reports back with a database notification (ADR-007, ADR-014).
type Job struct {
	Kind JobKind
	// Chunk is how many records or rows each job handles.
	Chunk int
	// Export holds an export's columns: a table's exporter, which the
	// resource reads through its record type.
	Export any
	// Import holds an import's columns, or nil for the resource form's
	// fields.
	Import []ImportColumn
}

// QueuedJob returns the job a runs on the queue, or false when a runs in
// the request.
func QueuedJob(a Any) (*Job, bool) {
	j := a.common().job

	return j, j != nil
}

// NewQueued makes a a queued action of kind, with a modal schema built
// for the resource that shows it. Tables use it for their export and
// import actions.
func NewQueued(a Any, job *Job, schemaFor func(env PageEnv) []schema.Component) {
	s := a.common()
	s.job = job
	s.schemaFor = schemaFor
}

// Queued runs the action on the queue: the run answers at once with a
// "started" notification, jobs then handle the selection a chunk at a
// time (500 records, or Chunked's size), and the user gets a database
// notification when they finish. Handle runs once per chunk, in its own
// transaction, as the user who started it. The resource needs the
// default model source, since chunks are read by key.
func (a *BulkAction[T]) Queued() *BulkAction[T] {
	a.job = &Job{Kind: BulkJob}

	return a
}

// ChunkOf returns the chunk size the job of a uses.
func ChunkOf(a Any, job *Job) int {
	if b, ok := a.(interface{ ChunkSize() int }); ok && b.ChunkSize() > 0 {
		return b.ChunkSize()
	}
	if job.Chunk > 0 {
		return job.Chunk
	}
	switch job.Kind {
	case ExportJob:
		return DefaultExportChunk
	case ImportJob:
		return DefaultImportChunk
	}

	return DefaultBulkChunk
}

// Chunked sets how many records or rows each job of an export or import
// handles. The defaults are 1,000 for exports and 500 for imports.
func (a *Action) Chunked(size int) *Action {
	if a.job != nil {
		a.job.Chunk = size
	}

	return a
}

// ImportColumn is a column of an import: a field of the resource's form
// that a column of the file fills.
type ImportColumn struct {
	// Name is the form field's name, such as "title".
	Name string
	// Label is shown in the column mapping; the default is the field's
	// label.
	Label lang.Text
	// Guess lists more file headers that map to the column on their own,
	// compared without case. The name and label always do.
	Guess []string
}

// ImportColumns returns the columns of an import: job's, or the top-level
// fields of the resource's form, labelled as the form labels them.
func ImportColumns(ctx context.Context, job *Job, env PageEnv) []ImportColumn {
	labels := map[string]lang.Text{}
	var names []string
	sc := schema.Context{Context: ctx, Operation: schema.Create, State: schema.State{}}
	for _, f := range env.Form().Fields() {
		info := f.FieldInfo(sc)
		if info.Virtual || !fromText(f) {
			continue
		}
		labels[info.Name] = info.Label
		names = append(names, info.Name)
	}
	if len(job.Import) > 0 {
		cols := make([]ImportColumn, len(job.Import))
		for i, c := range job.Import {
			if c.Label == "" {
				c.Label = labels[c.Name]
			}
			if c.Label == "" {
				c.Label = lang.Text(schema.Headline(c.Name))
			}
			cols[i] = c
		}
		return cols
	}
	cols := make([]ImportColumn, len(names))
	for i, name := range names {
		label := labels[name]
		if label == "" {
			label = lang.Text(schema.Headline(name))
		}
		cols[i] = ImportColumn{Name: name, Label: label}
	}

	return cols
}

// GuessHeader returns the header of headers that c maps to on its own, or
// "".
func (c ImportColumn) GuessHeader(ctx context.Context, headers []string) string {
	candidates := append([]string{c.Name, c.Label.Resolve(ctx), schema.Headline(c.Name)}, c.Guess...)
	for _, h := range headers {
		for _, want := range candidates {
			if normal(h) == normal(want) {
				return h
			}
		}
	}

	return ""
}

// fromText reports whether a CSV cell can fill f: not a file, a repeater,
// a key-value list or a hidden field.
func fromText(f schema.Field) bool {
	switch f.(type) {
	case *form.FileUploadField, *form.RepeaterField, *form.KeyValueField, *form.HiddenField, *form.CustomField:
		return false
	}

	return true
}

func normal(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))

	return strings.NewReplacer(" ", "", "_", "", "-", "").Replace(s)
}
