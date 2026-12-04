package schema

import (
	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/wire"
)

// Common holds the settings every component shares: where it sits in its
// parent's grid, when it shows, when it is disabled, and what it depends on.
// The framework reads it; components get it by embedding ComponentBase.
type Common struct {
	span    wire.Span
	spanSet bool
	// visible conditions must all hold for the component to show.
	visible []cond.Condition
	// disabled conditions disable the component when any holds.
	disabled       []cond.Condition
	disabledAlways bool
	visibleUsing   []func(Context) bool
	disabledUsing  []func(Context) bool
	dependsOn      []string
}

// DependsOn returns the paths the component depends on.
func (c *Common) DependsOn() []string { return c.dependsOn }

// shownBy reports whether the server-side visibility callbacks show the
// component.
func (c *Common) shownBy(ctx Context) bool {
	for _, fn := range c.visibleUsing {
		if !fn(ctx) {
			return false
		}
	}

	return true
}

// visibleTo reports whether the component shows for ctx's state.
func (c *Common) visibleTo(ctx Context) bool {
	if !c.shownBy(ctx) {
		return false
	}
	for _, condition := range c.visible {
		if !cond.Eval(condition, ctx.State, ctx.env()) {
			return false
		}
	}

	return true
}

// disabledFor reports whether the component is disabled for ctx's state.
func (c *Common) disabledFor(ctx Context) bool {
	if c.disabledAlways {
		return true
	}
	for _, fn := range c.disabledUsing {
		if fn(ctx) {
			return true
		}
	}
	for _, condition := range c.disabled {
		if cond.Eval(condition, ctx.State, ctx.env()) {
			return true
		}
	}

	return false
}

// always is a condition that always holds: an "and" with no operands.
var always = cond.Condition{Op: cond.OpAnd}

func (c *Common) visibleCondition() *cond.Condition {
	return combine(cond.OpAnd, c.visible)
}

func (c *Common) disabledCondition(ctx Context) *cond.Condition {
	if c.disabledAlways {
		return &always
	}
	for _, fn := range c.disabledUsing {
		if fn(ctx) {
			return &always
		}
	}

	return combine(cond.OpOr, c.disabled)
}

func combine(op cond.Op, cs []cond.Condition) *cond.Condition {
	switch len(cs) {
	case 0:
		return nil
	case 1:
		return &cs[0]
	}

	return &cond.Condition{Op: op, Args: cs}
}

// ComponentBase holds the settings every component shares. S is the
// concrete component type, so chains such as
// form.TextInput("title").VisibleWhen(...).Required() keep their type
// (ADR-005).
type ComponentBase[S any] struct {
	self   S
	common Common
}

// NewComponentBase returns the base of the component self.
func NewComponentBase[S any](self S) ComponentBase[S] {
	return ComponentBase[S]{self: self}
}

// Common returns the component's shared settings.
func (b *ComponentBase[S]) Common() *Common { return &b.common }

// ColumnSpan sets how many columns of its parent's grid the component
// spans.
func (b *ComponentBase[S]) ColumnSpan(n int) S {
	b.common.span.Cols = Grid{Default: n}
	b.common.span.Full = false
	b.common.spanSet = true

	return b.self
}

// ColumnSpanAt sets how many columns the component spans per breakpoint,
// such as schema.Grid{MD: 2, XL: 3}.
func (b *ComponentBase[S]) ColumnSpanAt(cols Grid) S {
	b.common.span.Cols = cols
	b.common.span.Full = false
	b.common.spanSet = true

	return b.self
}

// ColumnSpanFull makes the component span every column of its parent's grid.
func (b *ComponentBase[S]) ColumnSpanFull() S {
	b.common.span.Full = true
	b.common.spanSet = true

	return b.self
}

// ColumnStart makes the component start at column n of its parent's grid.
func (b *ComponentBase[S]) ColumnStart(n int) S {
	b.common.span.Start = Grid{Default: n}
	b.common.spanSet = true

	return b.self
}

// VisibleWhen shows the component only while c holds. The browser
// evaluates c as the user types, and the server again on submit: a hidden
// field is neither validated nor saved (ADR-002).
func (b *ComponentBase[S]) VisibleWhen(c cond.Condition) S {
	b.common.visible = append(b.common.visible, c)

	return b.self
}

// HiddenWhen hides the component while c holds.
func (b *ComponentBase[S]) HiddenWhen(c cond.Condition) S {
	return b.VisibleWhen(c.Not())
}

// VisibleOn shows the component only for the given operations.
func (b *ComponentBase[S]) VisibleOn(ops ...Operation) S {
	return b.VisibleWhen(onOperation(ops))
}

// HiddenOn hides the component for the given operations.
func (b *ComponentBase[S]) HiddenOn(ops ...Operation) S {
	return b.VisibleWhen(onOperation(ops).Not())
}

// VisibleUsing shows the component only when fn returns true. fn runs on
// the server, when the page renders and when an eval response re-renders
// the component, so it may check permissions or the record. A component it
// hides is left out of the page, and its value is never sent to the
// browser, validated or saved.
func (b *ComponentBase[S]) VisibleUsing(fn func(c Context) bool) S {
	b.common.visibleUsing = append(b.common.visibleUsing, fn)

	return b.self
}

// HiddenUsing hides the component when fn returns true; see VisibleUsing.
func (b *ComponentBase[S]) HiddenUsing(fn func(c Context) bool) S {
	return b.VisibleUsing(func(c Context) bool { return !fn(c) })
}

// Disabled disables the component and everything in it. Disabled fields
// are shown but neither validated nor saved.
func (b *ComponentBase[S]) Disabled() S {
	b.common.disabledAlways = true

	return b.self
}

// DisabledWhen disables the component while c holds.
func (b *ComponentBase[S]) DisabledWhen(c cond.Condition) S {
	b.common.disabled = append(b.common.disabled, c)

	return b.self
}

// DisabledOn disables the component for the given operations, such as a
// slug that may not change after create.
func (b *ComponentBase[S]) DisabledOn(ops ...Operation) S {
	return b.DisabledWhen(onOperation(ops))
}

// DisabledUsing disables the component when fn returns true. fn runs on
// the server, when the page renders and on submit.
func (b *ComponentBase[S]) DisabledUsing(fn func(c Context) bool) S {
	b.common.disabledUsing = append(b.common.disabledUsing, fn)

	return b.self
}

// DependsOn re-renders the component on the server when one of paths
// changes, which makes the fields at paths live. Use it for options,
// labels or server visibility computed from other fields. Paths are
// relative to the component's repeater item unless they start with "/".
func (b *ComponentBase[S]) DependsOn(paths ...string) S {
	b.common.dependsOn = append(b.common.dependsOn, paths...)

	return b.self
}

func onOperation(ops []Operation) cond.Condition {
	names := make([]string, len(ops))
	for i, op := range ops {
		names[i] = string(op)
	}

	return cond.OnOperation(names...)
}
