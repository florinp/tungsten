package form

import (
	"context"
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// Option is one choice of a select, radio, checkbox list or toggle buttons
// field.
type Option struct {
	Value       string
	Label       lang.Text
	Description lang.Text
	Icon        icon.Icon
	Color       theme.Color
	Disabled    bool
}

func wireOptions(options []Option) []wire.Option {
	out := make([]wire.Option, len(options))
	for i, o := range options {
		out[i] = wire.Option{
			Value:       o.Value,
			Label:       string(o.Label),
			Description: string(o.Description),
			Icon:        string(o.Icon),
			Color:       string(o.Color),
			Disabled:    o.Disabled,
		}
	}

	return out
}

// choices holds the options of a field that picks from a list, given
// statically or computed per request.
type choices struct {
	options []Option
	from    func(c schema.Context) ([]Option, error)
	custom  bool
}

func (ch *choices) list(c schema.Context) ([]Option, error) {
	if ch.from == nil {
		return ch.options, nil
	}
	options, err := ch.from(c)
	if err != nil {
		return nil, fmt.Errorf("form: computing options: %w", err)
	}

	return options, nil
}

// rule returns the rule that the value, or each value of a list, is one of
// the options. Computed options are computed when the rule runs, with the
// submitted state.
func (ch *choices) rule(c schema.Context) []validation.Rule {
	if ch.custom {
		return nil
	}
	if ch.from == nil {
		return []validation.Rule{rule.In(optionValues(ch.options)...)}
	}

	return []validation.Rule{optionsRule{c: c, from: ch.from}}
}

func optionValues(options []Option) []string {
	values := make([]string, 0, len(options))
	for _, o := range options {
		if !o.Disabled {
			values = append(values, o.Value)
		}
	}

	return values
}

// optionsRule checks a value against options computed for the submitted
// state.
type optionsRule struct {
	c    schema.Context
	from func(c schema.Context) ([]Option, error)
}

func (r optionsRule) Validate(ctx context.Context, f validation.Field) error {
	c := r.c
	c.Context = ctx
	options, err := r.from(c)
	if err != nil {
		return fmt.Errorf("form: computing options: %w", err)
	}

	return rule.In(optionValues(options)...).Validate(ctx, f)
}
