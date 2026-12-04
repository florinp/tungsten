package resource

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/csvfile"
	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/wire"
)

// Queued actions (ADR-007) run on the queue as a job batch. The run
// request authorizes and validates as any action run does, records a run
// row, dispatches the batch and answers with a "started" notification.
// Each job then resolves the action again from the run row, as the user
// who started it, and checks the list page's ViewAny and the action's own
// authorization before it touches a record. The batch's callback writes
// the result and notifies the user through the database channel.

// Queues reports whether the resource's table has actions that run on the
// queue, which report back through database notifications.
func (r *Resource[T]) Queues() bool { return len(r.table().QueuedActions()) > 0 }

// checkQueued reports queued actions the resource cannot run.
func (r *Resource[T]) checkQueued() []error {
	var errs []error
	for _, a := range r.table().QueuedActions() {
		job, _ := action.QueuedJob(a)
		switch {
		case r.relation != nil:
			errs = append(errs, fmt.Errorf("action %q runs on the queue, which relation managers don't support yet", a.Name()))
		case job.Kind == action.BulkJob && r.custom != nil:
			errs = append(errs, fmt.Errorf("action %q is queued, which needs the default model source: chunks are read by key", a.Name()))
		}
	}
	for _, kind := range []PageKind{ListPage, CreatePage, EditPage, ViewPage} {
		for _, a := range r.headerActions(kind) {
			if _, ok := action.QueuedJob(a); ok {
				errs = append(errs, fmt.Errorf("action %q runs on the queue, so it belongs in the table's header actions, not the page's", a.Name()))
			}
		}
	}

	return errs
}

// startRun starts a queued action whose stack s has resolved and whose
// modal state has been validated.
func (r *Resource[T]) startRun(req *web.Request, s *stack[T], job *action.Job) *web.Response {
	if r.relation != nil {
		return web.Fail(errUnknownAction)
	}
	top := s.top()
	if s.sel != nil && !s.sel.All && len(s.sel.Keys) == 0 {
		return web.Fail(errNoSelection)
	}
	payload := runs.Payload{Selection: s.sel, Data: top.c.Data, Chunk: action.ChunkOf(top.act, job)}
	if payload.Selection == nil {
		payload.Selection = &wire.Selection{All: true}
	}
	run := runs.Run{
		Kind:     string(job.Kind),
		UserID:   r.host.UserKey(req),
		Panel:    r.host.ID(),
		Resource: r.config.Slug,
		Action:   top.id,
		Locale:   lang.Locale(req),
	}
	if key, ok := tenancy.Key(req); ok {
		run.Tenant = key
	}

	switch job.Kind {
	case action.ExportJob:
		names := top.c.Data.Strings("columns")
		payload.Columns = names
		total, err := r.selectionCount(req, s.table, payload.Selection)
		if err != nil {
			return web.Fail(err)
		}
		run.Total = total
		payload.Parts = max(1, (total+payload.Chunk-1)/payload.Chunk)
	case action.ImportJob:
		if err := r.can(Context{Context: req, Panel: r.host.ID(), Page: ListPage}, Create, nil); err != nil {
			return web.Fail(err)
		}
		rows, res, err := r.prepareImport(req, s, job, &payload)
		if err != nil {
			return web.Fail(err)
		}
		if res != nil {
			return res
		}
		run.Total = rows
	case action.BulkJob:
		total, err := r.selectionCount(req, s.table, payload.Selection)
		if err != nil {
			return web.Fail(err)
		}
		run.Total = total
		payload.Parts = 1
	}

	run, err := runs.Create(req, run, payload)
	if err != nil {
		return web.Fail(err)
	}
	if err := runs.Dispatch(req, run, payload.Parts); err != nil {
		return web.Fail(err)
	}
	notify.FlashAction(req, wire.ActionOutcome{Action: top.id, Status: wire.OutcomeSuccess},
		notify.Info(lang.Key("actions.queued.started.title")).Body(lang.Key("actions.queued.started.body")))

	return web.Back()
}

// prepareImport reads the uploaded file: its header, its row count and
// the offsets of its chunks, and maps each import column to a file
// column. A file with no rows, or that is no CSV, gets a response that
// keeps the modal open.
func (r *Resource[T]) prepareImport(req *web.Request, s *stack[T], job *action.Job, payload *runs.Payload) (int, *web.Response, error) {
	top := s.top()
	// Modal fields save nothing, so the staged file is claimed here.
	source, err := csvfile.Claim(req, "file", top.c.Data["file"], table.ImportDirectory)
	if errors.Is(err, csvfile.ErrNoFile) {
		return 0, nil, errUnknownAction
	}
	if err != nil {
		return 0, nil, err
	}
	disk := storage.From(req)
	f, err := disk.ReadStream(req, source)
	if err != nil {
		return 0, nil, err
	}
	header, rows, offsets, err := csvfile.Chunks(f, payload.Chunk)
	f.Close()
	if err != nil {
		_ = disk.Delete(req, source)
		notify.FlashAction(req, wire.ActionOutcome{Action: top.id, Status: wire.OutcomeFailed},
			notify.Danger(lang.Key("actions.import.unreadable.title")).Body(lang.Key("actions.import.unreadable.body")))
		return 0, web.Back(), nil
	}
	if rows == 0 {
		_ = disk.Delete(req, source)
		notify.FlashAction(req, wire.ActionOutcome{Action: top.id, Status: wire.OutcomeFailed},
			notify.Warning(lang.Key("actions.import.empty.title")).Body(lang.Key("actions.import.empty.body")))
		return 0, web.Back(), nil
	}
	payload.Source = source
	payload.Header = header
	payload.Offsets = offsets
	payload.Parts = len(offsets)
	payload.Mapping = map[string]int{}
	for _, col := range action.ImportColumns(req, job, s.env) {
		chosen := top.c.Data.String(table.ImportColumnField(col.Name))
		if i := slices.Index(header, chosen); chosen != "" && i >= 0 {
			payload.Mapping[col.Name] = i
		}
	}

	return rows, nil, nil
}

// selectionCount counts the records sel selects in t.
func (r *Resource[T]) selectionCount(ctx context.Context, t *table.Table[T], sel *wire.Selection) (int, error) {
	q, selected, err := r.selection(ctx, t, sel)
	if err != nil {
		return 0, err
	}
	if selected != nil {
		return selected(ctx).Count(ctx)
	}
	if !sel.All {
		return len(sel.Keys), nil
	}
	q.Page, q.PerPage, q.Simple = 1, 1, false
	page, err := r.custom.List(ctx, q)
	if err != nil {
		return 0, err
	}

	return max(0, page.Total-len(sel.Except)), nil
}

// selection returns the table query sel was made under, and for a model
// source, the query of the records it selects.
func (r *Resource[T]) selection(ctx context.Context, t *table.Table[T], sel *wire.Selection) (data.Query, func(ctx context.Context) *model.Builder[T], error) {
	values, err := url.ParseQuery(sel.Query)
	if err != nil {
		return data.Query{}, nil, &table.ErrBadQuery{Message: lang.T(ctx, "tables.errors.selection-malformed")}
	}
	fields := r.source.Fields()
	q, _, err := t.Parse(ctx, values, fields)
	if err != nil {
		return data.Query{}, nil, err
	}
	if r.custom != nil {
		return q, nil, nil
	}
	if !sel.All {
		return q, func(ctx context.Context) *model.Builder[T] {
			return t.EagerLoad(r.source.WhereKeys(r.source.Builder(ctx), sel.Keys))
		}, nil
	}

	return q, func(ctx context.Context) *model.Builder[T] {
		b := t.Apply(table.Context{Context: ctx, Panel: r.host.ID()}, fields, q, r.source.Builder(ctx))
		return r.source.WhereNotKeys(b, sel.Except)
	}, nil
}

// queued is a run's action, resolved again for one of its jobs.
type queued[T any] struct {
	act   action.Any
	job   *action.Job
	table *table.Table[T]
	env   action.Env[T]
	c     action.Context
	p     runs.Payload
}

var errRunGone error = &action.Error{Status: http.StatusForbidden, Message: lang.Key("actions.queued.unavailable")}

// resolveRun finds a run's action on the list page's table and checks
// that the user, whom ctx is signed in as, may still see the page and run
// the action.
func (r *Resource[T]) resolveRun(ctx context.Context, run runs.Run) (*queued[T], error) {
	p, err := run.Decode()
	if err != nil {
		return nil, err
	}
	c := Context{Context: ctx, Panel: r.host.ID(), Page: ListPage}
	if err := r.can(c, ViewAny, nil); err != nil {
		return nil, err
	}
	t := r.table()
	env := r.env(pageCtx[T]{kind: ListPage, c: c})
	ac := action.NewContext(ctx, p.Data)
	q := &queued[T]{table: t, env: env, c: ac, p: p}
	if a, ok := t.FindHeaderAction(run.Action); ok {
		q.act, err = a, a.Allowed(ac, env)
	} else if b, ok := t.FindBulkAction(run.Action); ok {
		q.act, err = b, b.Allowed(ac, env)
	} else {
		return nil, errRunGone
	}
	if err != nil {
		return nil, err
	}
	job, ok := action.QueuedJob(q.act)
	if !ok || string(job.Kind) != run.Kind {
		return nil, errRunGone
	}
	q.job = job
	if job.Kind == action.ImportJob {
		// An import creates records.
		if err := r.can(c, Create, nil); err != nil {
			return nil, err
		}
	}
	if p.Selection == nil {
		p.Selection = &wire.Selection{All: true}
		q.p = p
	}

	return q, nil
}

// RunPart runs part n of a run, or the chunk of a queued bulk action
// after the key after. ctx is signed in as the run's user.
func (r *Resource[T]) RunPart(ctx context.Context, run runs.Run, n int, after string) (string, bool, error) {
	q, err := r.resolveRun(ctx, run)
	if err != nil {
		return "", false, err
	}
	switch q.job.Kind {
	case action.ExportJob:
		return "", false, r.exportPart(ctx, run, q, n)
	case action.ImportJob:
		return "", false, r.importPart(ctx, run, q, n)
	}

	return r.bulkPart(ctx, run, q, after)
}

// exportPart writes page n of the selection to the run's part file n.
func (r *Resource[T]) exportPart(ctx context.Context, run runs.Run, q *queued[T], n int) error {
	e, ok := table.ExporterOf[T](q.job)
	if !ok {
		return errRunGone
	}
	query, selected, err := r.selection(ctx, q.table, q.p.Selection)
	if err != nil {
		return err
	}
	query.Page, query.PerPage, query.Simple = n, q.p.Chunk, true
	var recs []T
	switch {
	case selected != nil:
		page, err := r.source.ListFrom(ctx, selected(ctx), query)
		if err != nil {
			return err
		}
		recs = page.Items
	case q.p.Selection.All:
		page, err := r.custom.List(ctx, query)
		if err != nil {
			return err
		}
		for _, rec := range page.Items {
			if !slices.Contains(q.p.Selection.Except, r.keyOf(rec)) {
				recs = append(recs, rec)
			}
		}
	default:
		keys := q.p.Selection.Keys
		from := min((n-1)*q.p.Chunk, len(keys))
		for _, key := range keys[from:min(from+q.p.Chunk, len(keys))] {
			rec, err := r.custom.Find(ctx, key)
			if db.IsNotFound(err) {
				continue
			}
			if err != nil {
				return err
			}
			recs = append(recs, rec)
		}
	}

	w := csvfile.NewWriter()
	if err := e.Write(ctx, w, q.p.Columns, recs); err != nil {
		return err
	}
	body, err := w.Bytes()
	if err != nil {
		return err
	}
	if err := storage.From(ctx).Put(ctx, runs.Part(run.ID, n), body); err != nil {
		return err
	}

	return runs.Count(ctx, run.ID, len(recs), 0, 0)
}

// importPart imports chunk n of the run's file: each row is validated with
// the resource form's rules and saved through the create pipeline. Rows
// that fail are written, with their errors, to the run's part file n.
func (r *Resource[T]) importPart(ctx context.Context, run runs.Run, q *queued[T], n int) error {
	if n < 1 || n > len(q.p.Offsets) {
		return errRunGone
	}
	failed := csvfile.NewWriter()
	processed, failures := 0, 0
	err := csvfile.ReadChunk(ctx, storage.From(ctx), q.p.Source, q.p.Offsets[n-1], q.p.Chunk, func(row []string) error {
		processed++
		problems, err := r.importRow(ctx, q, row)
		if err != nil {
			return err
		}
		if len(problems) == 0 {
			return nil
		}
		failures++
		out := make([]string, len(q.p.Header)+1)
		copy(out, row)
		out[len(out)-1] = strings.Join(problems, " ")
		return failed.Write(out)
	})
	if err != nil {
		return err
	}
	if failures > 0 {
		body, err := failed.Bytes()
		if err != nil {
			return err
		}
		if err := storage.From(ctx).Put(ctx, runs.Part(run.ID, n), body); err != nil {
			return err
		}
	}

	return runs.Count(ctx, run.ID, processed, failures, 0)
}

// importRow validates and saves one row, and returns what is wrong with
// it, if anything. An error is returned only for a failure that is not
// the row's fault, such as a lost database connection.
func (r *Resource[T]) importRow(ctx context.Context, q *queued[T], row []string) ([]string, error) {
	f := r.form()
	sc := schema.Context{Context: ctx, Operation: schema.Create, State: schema.State{}}
	state := defaults(f, sc)
	fields := map[string]schema.Field{}
	for _, field := range f.Fields() {
		fields[field.FieldInfo(sc).Name] = field
	}
	for name, i := range q.p.Mapping {
		if i >= len(row) {
			continue
		}
		cell := strings.TrimSpace(row[i])
		if cell == "" {
			continue
		}
		state[name] = r.cellValue(name, cell, fields[name])
	}
	sc.State = state
	entries := f.Entries(sc)
	errs, err := validate.Entries(sc, entries, r.uniqueRules(sc, nil))
	if err != nil {
		return nil, err
	}
	if len(errs) == 0 {
		err = q.env.Create(ctx, schema.Dehydrate(entries, sc.State))
		if input, ok := errors.AsType[*web.InputError](err); ok {
			errs, err = input.Fields, nil
		}
	}
	if status := web.StatusOf(err); err != nil && status >= 400 && status < 500 {
		return []string{err.Error()}, nil
	}
	if err != nil {
		return nil, err
	}

	return messages(errs), nil
}

func messages(errs validation.Errors) []string {
	var out []string
	for _, msgs := range errs.All() {
		out = append(out, msgs...)
	}

	return out
}

// cellValue converts a CSV cell to the state of the form field named name:
// a number or a bool for a record field of that kind, a list for a field
// that holds several values, else the text.
func (r *Resource[T]) cellValue(name, cell string, field schema.Field) any {
	switch f := field.(type) {
	case *form.TagsInputField, *form.CheckboxListField:
		return splitList(cell)
	case *form.SelectField:
		if f.IsMultiple() {
			return splitList(cell)
		}
	case *form.ToggleField, *form.CheckboxField:
		if b, ok := parseBool(cell); ok {
			return b
		}
		return cell
	}
	fd, ok := r.source.Fields().Field(name)
	if !ok {
		return cell
	}
	t := fd.Type
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		if v, err := strconv.ParseFloat(cell, 64); err == nil {
			return v
		}
	case reflect.Bool:
		if b, ok := parseBool(cell); ok {
			return b
		}
	}

	return cell
}

func splitList(cell string) []any {
	var out []any
	for part := range strings.SplitSeq(cell, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}

	return out
}

func parseBool(s string) (bool, bool) {
	switch strings.ToLower(s) {
	case "1", "true", "yes", "y", "on":
		return true, true
	case "0", "false", "no", "n", "off":
		return false, true
	}

	return false, false
}

// bulkPart runs a queued bulk action on the chunk of the selection after
// the key after, in key order, in a transaction.
func (r *Resource[T]) bulkPart(ctx context.Context, run runs.Run, q *queued[T], after string) (string, bool, error) {
	a, ok := q.act.(*action.BulkAction[T])
	if !ok {
		return "", false, errRunGone
	}
	_, selected, err := r.selection(ctx, q.table, q.p.Selection)
	if err != nil {
		return "", false, err
	}
	if selected == nil {
		return "", false, errRunGone
	}
	key := r.source.Fields().Key().Column
	b := selected(ctx)
	if after != "" {
		b = b.Where(key, ">", after)
	}
	recs, err := b.OrderBy(key).Limit(q.p.Chunk).Get(ctx)
	if err != nil {
		return "", false, err
	}
	skipped := 0
	err = db.Transaction(ctx, func(ctx context.Context) error {
		c := q.c
		c.Context = ctx
		var err error
		skipped, err = a.RunChunk(c, q.env, recs)
		return err
	})
	if err != nil {
		return "", false, err
	}
	if err := runs.Count(ctx, run.ID, len(recs), 0, skipped); err != nil {
		return "", false, err
	}
	if len(recs) < q.p.Chunk || len(recs) == 0 {
		return "", false, nil
	}

	return r.keyOf(recs[len(recs)-1]), true, nil
}

// FinishRun writes a run's result and returns the notification for its
// user: failed is nil when every part succeeded.
func (r *Resource[T]) FinishRun(ctx context.Context, run runs.Run, failed error) (notify.Notification, error) {
	q, err := r.resolveRun(ctx, run)
	if err != nil {
		_ = runs.Finish(ctx, run.ID, runs.Failed, "")
		return notify.Danger(lang.Key("actions.queued.failed.title")).Body(lang.Key("actions.queued.unavailable")), nil
	}
	if failed != nil {
		if err := runs.Finish(ctx, run.ID, runs.Failed, ""); err != nil {
			return notify.Notification{}, err
		}
		switch q.job.Kind {
		case action.ExportJob:
			return notify.Danger(lang.Key("actions.export.failed.title")).Body(lang.Key("actions.queued.failed.body")).Type("export"), nil
		case action.ImportJob:
			return notify.Danger(lang.Key("actions.import.failed.title")).Body(lang.Key("actions.queued.failed.body")).Type("import"), nil
		}
		return action.FailureNotification(q.act).Type("bulk"), nil
	}

	switch q.job.Kind {
	case action.ExportJob:
		e, ok := table.ExporterOf[T](q.job)
		if !ok {
			return notify.Notification{}, errRunGone
		}
		file := runs.Dir(run.ID) + "/" + r.config.Slug + "-" + strings.ToLower(run.ID[:10]) + ".csv"
		head := csvfile.Row(e.Header(ctx, q.p.Columns))
		if err := csvfile.Join(ctx, storage.From(ctx), file, head, runs.Parts(run.ID, q.p.Parts)); err != nil {
			return notify.Notification{}, err
		}
		if err := runs.Finish(ctx, run.ID, runs.Completed, file); err != nil {
			return notify.Notification{}, err
		}
		return notify.Success(lang.Key("actions.export.done.title")).
			Body(lang.Key("actions.export.done.body", lang.Args{"count": run.Processed})).
			Action(lang.Key("actions.export.download"), r.host.Path(ctx)+"/-/exports/"+run.ID+"/download").
			Type("export"), nil

	case action.ImportJob:
		file := ""
		if run.Failed > 0 {
			file = runs.Dir(run.ID) + "/failed-rows.csv"
			head := csvfile.Row(append(slices.Clone(q.p.Header), lang.T(ctx, "actions.import.error-column")))
			if err := csvfile.Join(ctx, storage.From(ctx), file, head, runs.Parts(run.ID, q.p.Parts)); err != nil {
				return notify.Notification{}, err
			}
		}
		if err := runs.Finish(ctx, run.ID, runs.Completed, file); err != nil {
			return notify.Notification{}, err
		}
		imported := run.Processed - run.Failed
		if run.Failed == 0 {
			return notify.Success(lang.Key("actions.import.done.title")).
				Body(lang.Key("actions.import.done.body", lang.Args{"count": imported})).Type("import"), nil
		}
		return notify.Warning(lang.Key("actions.import.partial.title")).
			Body(lang.Key("actions.import.partial.body", lang.Args{"count": imported, "failed": run.Failed, "total": run.Processed})).
			Action(lang.Key("actions.import.download-failed"), r.host.Path(ctx)+"/-/imports/"+run.ID+"/failed-rows").
			Type("import"), nil
	}

	if err := runs.Finish(ctx, run.ID, runs.Completed, ""); err != nil {
		return notify.Notification{}, err
	}
	a, ok := q.act.(*action.BulkAction[T])
	if !ok {
		return notify.Notification{}, errRunGone
	}

	return a.Outcome(q.c, run.Processed, run.Skipped).Type("bulk"), nil
}

// CleanupRun deletes a run's part files, and an import's uploaded file.
func (r *Resource[T]) CleanupRun(ctx context.Context, run runs.Run) error {
	p, err := run.Decode()
	if err != nil {
		return err
	}
	disk := storage.From(ctx)
	var errs []error
	for _, part := range runs.Parts(run.ID, p.Parts) {
		if ok, _ := disk.Exists(ctx, part); ok {
			errs = append(errs, disk.Delete(ctx, part))
		}
	}
	if p.Source != "" {
		if ok, _ := disk.Exists(ctx, p.Source); ok {
			errs = append(errs, disk.Delete(ctx, p.Source))
		}
	}

	return errors.Join(errs...)
}
