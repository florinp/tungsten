package admin

import (
	"context"

	"go.laravel.com/validation"
)

// atLeastOne requires a number of at least 1, such as a rating of one star.
type atLeastOne struct{}

func (atLeastOne) Validate(_ context.Context, f validation.Field) error {
	if n, ok := f.Value.(float64); ok && n >= 1 {
		return nil
	}

	return f.Fail("The :attribute field needs at least one star.")
}
