// Package runs stores the runs of queued actions: exports, imports and
// queued bulk actions (ADR-007). A run row records who started the action,
// where, and on what, so each queued job can resolve and authorize the
// action again, and counts the job's progress.
package runs

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/str"

	"github.com/florinp/tungsten/wire"
)

// Table is the table runs are stored in.
const Table = "tungsten_runs"

// Migration creates the runs table.
var Migration = db.Migration{
	Name: "2026_12_04_100001_create_tungsten_runs_table",
	Run: func(ctx context.Context) error {
		return schema.Create(ctx, Table, func(t *schema.Blueprint) {
			t.String("id").Length(26).Primary()
			t.String("kind")
			t.String("user_id")
			t.String("panel")
			t.String("resource")
			t.String("action")
			t.String("locale").Default("")
			t.Text("payload")
			t.Integer("total").Default(0)
			t.Integer("processed").Default(0)
			t.Integer("failed").Default(0)
			t.Integer("skipped").Default(0)
			t.String("file").Default("")
			t.String("status").Default(Running)
			t.Timestamp("created_at")
			t.Timestamp("finished_at").Nullable()
			t.Index("user_id", "panel")
		})
	},
}

// TenantMigration adds the tenant a run was started in (M10).
var TenantMigration = db.Migration{
	Name: "2026_12_05_100001_add_tenant_to_tungsten_runs_table",
	Run: func(ctx context.Context) error {
		return schema.Alter(ctx, Table, func(t *schema.Blueprint) {
			t.String("tenant").Default("")
		})
	},
}

// Kinds of run, as action.JobKind names them.
const (
	KindExport = "export"
	KindImport = "import"
	KindBulk   = "bulk"
)

// Statuses of a run.
const (
	Running   = "running"
	Completed = "completed"
	Failed    = "failed"
)

// Run is one run of a queued action.
type Run struct {
	ID string
	// Kind is the action's job kind: "export", "import" or "bulk".
	Kind string
	// UserID is the key of the user who started the run.
	UserID string
	Panel  string
	// Resource is the slug of the resource whose table holds the action.
	Resource string
	// Action is the action's node ID, such as "table.main.header.export".
	Action string
	// Locale is the locale of the request that started the run.
	Locale string
	// Tenant is the route key of the tenant the run was started in, in a
	// panel with tenancy; its jobs run in that tenant.
	Tenant    string
	Payload   string
	Total     int
	Processed int
	Failed    int
	Skipped   int
	// File is the path of the run's result on the disk: an export's CSV,
	// or an import's failed rows.
	File       string
	Status     string
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// Payload is what a run's jobs need besides the run's row.
type Payload struct {
	// Selection is what the action runs on: a bulk selection, or an
	// export's table query as an "all matching" selection.
	Selection *wire.Selection `json:"selection,omitzero"`
	// Data is the action modal's validated state.
	Data  map[string]any `json:"data,omitzero"`
	Chunk int            `json:"chunk"`
	Parts int            `json:"parts"`
	// Columns are the names of an export's columns.
	Columns []string `json:"columns,omitzero"`
	// Source is an import's uploaded file, on the app's default disk.
	Source string `json:"source,omitzero"`
	// Header is an import file's header row; Mapping maps each import
	// column's name to the index of the file column that fills it.
	Header  []string       `json:"header,omitzero"`
	Mapping map[string]int `json:"mapping,omitzero"`
	// Offsets are the byte offsets of an import's chunks in its file.
	Offsets []int64 `json:"offsets,omitzero"`
}

// Decode returns the run's payload.
func (r Run) Decode() (Payload, error) {
	var p Payload
	err := json.Unmarshal([]byte(r.Payload), &p)

	return p, err
}

// Create stores a new run with payload p and returns it with its ID.
func Create(ctx context.Context, r Run, p Payload) (Run, error) {
	encoded, err := json.Marshal(p)
	if err != nil {
		return Run{}, err
	}
	r.ID = str.ULID()
	r.Payload = string(encoded)
	r.Status = Running
	r.CreatedAt = date.Now(ctx).UTC()
	err = db.Table(Table).Insert(ctx, db.Values{
		"id":         r.ID,
		"kind":       r.Kind,
		"user_id":    r.UserID,
		"panel":      r.Panel,
		"resource":   r.Resource,
		"action":     r.Action,
		"locale":     r.Locale,
		"tenant":     r.Tenant,
		"payload":    r.Payload,
		"total":      r.Total,
		"status":     r.Status,
		"created_at": r.CreatedAt,
	})

	return r, err
}

// Find returns the run with ID id.
func Find(ctx context.Context, id string) (Run, error) {
	return db.Table(Table).WhereEq("id", id).First[Run](ctx)
}

// Count adds to a run's counters.
func Count(ctx context.Context, id string, processed, failed, skipped int) error {
	for column, n := range map[string]int{"processed": processed, "failed": failed, "skipped": skipped} {
		if n == 0 {
			continue
		}
		if _, err := db.Table(Table).WhereEq("id", id).Increment(ctx, column, n); err != nil {
			return err
		}
	}

	return nil
}

// Finish records a run's end, and its result file when it has one.
func Finish(ctx context.Context, id, status, file string) error {
	_, err := db.Table(Table).WhereEq("id", id).Update(ctx, db.Values{
		"status":      status,
		"file":        file,
		"finished_at": date.Now(ctx).UTC(),
	})

	return err
}

// Dir is the directory of a run's files on the app's default disk.
func Dir(id string) string { return "tungsten-runs/" + id }

// Part is the path of a run's part file n, counting from 1.
func Part(id string, n int) string { return fmt.Sprintf("%s/part-%06d.csv", Dir(id), n) }

// Parts lists the paths of a run's n part files, in order.
func Parts(id string, n int) []string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = Part(id, i+1)
	}

	return parts
}

// Finished lists the runs that finished before cutoff, for pruning.
func Finished(ctx context.Context, cutoff time.Time) ([]Run, error) {
	return db.Table(Table).WhereNotNull("finished_at").WhereLt("finished_at", cutoff).Get[Run](ctx)
}

// Delete deletes a run's row.
func Delete(ctx context.Context, id string) error {
	_, err := db.Table(Table).WhereEq("id", id).Delete(ctx)

	return err
}
