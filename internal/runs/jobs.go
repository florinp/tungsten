package runs

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/queue"
)

// Runner runs the steps of a run: the tungsten package registers one,
// which finds the run's panel, signs in its user, and hands the step to
// the run's resource.
type Runner interface {
	// Part runs part n of the run, or for a queued bulk action, the chunk
	// after the key after. more asks for another part, after next.
	Part(ctx context.Context, run Run, n int, after string) (next string, more bool, err error)
	// Done finishes a run: failed is nil when every part succeeded.
	Done(ctx context.Context, run Run, failed error) error
	// Cleanup deletes a run's part files once every part has finished.
	Cleanup(ctx context.Context, run Run) error
}

// Service holds the app's Runner, so jobs can reach it.
type Service struct{ Runner Runner }

func runner(ctx context.Context) Runner { return laravel.ServicesOf[*Service](ctx).Runner }

// Jobs are the job and callback types the package registers.
var Jobs = []any{PartJob{}, DoneJob{}}

// PartJob runs one part of a run.
type PartJob struct {
	Run string
	N   int
	// After is the key a queued bulk action's chunk starts after.
	After string
}

// JobName keeps the name stable across refactors.
func (PartJob) JobName() string { return "tungsten.runs.part" }

// JobOptions runs each part once: a retry would count and import its rows
// twice.
func (PartJob) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 10 * time.Minute}
}

// Handle runs the part.
func (j PartJob) Handle(ctx context.Context) error {
	run, err := Find(ctx, j.Run)
	if err != nil {
		return err
	}
	next, more, err := runner(ctx).Part(ctx, run, j.N, j.After)
	if err != nil {
		return err
	}
	if more {
		queue.AttemptOf(ctx).AddToBatch(PartJob{Run: j.Run, N: j.N + 1, After: next})
	}

	return nil
}

// DoneJob is the batch callback of a run.
type DoneJob struct{ Run string }

// JobName keeps the name stable across refactors.
func (DoneJob) JobName() string { return "tungsten.runs.done" }

// Then finishes a run whose parts all succeeded.
func (c DoneJob) Then(ctx context.Context) error {
	run, err := Find(ctx, c.Run)
	if err != nil {
		return err
	}

	return runner(ctx).Done(ctx, run, nil)
}

// Catch finishes a run with a part that failed.
func (c DoneJob) Catch(ctx context.Context, failed error) error {
	run, err := Find(ctx, c.Run)
	if err != nil {
		return err
	}

	return runner(ctx).Done(ctx, run, failed)
}

// Finally deletes the run's part files.
func (c DoneJob) Finally(ctx context.Context) error {
	run, err := Find(ctx, c.Run)
	if err != nil {
		return err
	}

	return runner(ctx).Cleanup(ctx, run)
}

// Dispatch dispatches the batch of run: one job per part, or for a queued
// bulk action, one job that adds the next.
func Dispatch(ctx context.Context, run Run, parts int) error {
	jobs := make([]any, max(parts, 1))
	for i := range jobs {
		jobs[i] = PartJob{Run: run.ID, N: i + 1}
	}
	done := DoneJob{Run: run.ID}
	_, err := queue.NewBatch(jobs...).Name("tungsten " + run.Kind + " " + run.ID).Then(done).Catch(done).Finally(done).Dispatch(ctx)

	return err
}
