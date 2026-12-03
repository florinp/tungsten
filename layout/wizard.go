package layout

import (
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// WizardLayout splits a form into steps shown one at a time. Before the
// browser leaves a step, the server validates that step's fields through
// /-/validate-step; the final submit validates everything again. On a page
// form, the wizard's buttons replace the form's submit button.
type WizardLayout struct {
	schema.ComponentBase[*WizardLayout]
	steps       []*StepLayout
	skippable   bool
	startOn     int
	submitLabel lang.Text
}

// Wizard returns a wizard of steps.
func Wizard(steps ...*StepLayout) *WizardLayout {
	l := &WizardLayout{steps: steps}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Skippable lets the user open any step without completing the ones before
// it, such as on an edit form.
func (l *WizardLayout) Skippable() *WizardLayout {
	l.skippable = true

	return l
}

// StartOn opens the step at index i first.
func (l *WizardLayout) StartOn(i int) *WizardLayout {
	l.startOn = i

	return l
}

// SubmitLabel sets the label of the last step's submit button. The default
// is the form's own submit label.
func (l *WizardLayout) SubmitLabel(label lang.Text) *WizardLayout {
	l.submitLabel = label

	return l
}

// Components returns the steps.
func (l *WizardLayout) Components() []schema.Component {
	out := make([]schema.Component, len(l.steps))
	for i, s := range l.steps {
		out[i] = s
	}

	return out
}

// ID returns the wizard's node ID.
func (l *WizardLayout) ID(at schema.Location) string { return at.LayoutID("wizard", "") }

// Node renders the wizard; each step is a child node.
func (l *WizardLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.Components())
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:       id,
		Type:     "layout.wizard",
		Props:    wire.WizardProps{Skippable: l.skippable, StartOn: l.startOn, SubmitLabel: string(l.submitLabel)},
		Children: nodes,
	}, nil
}

// StepLayout is one step of a WizardLayout.
type StepLayout struct {
	schema.ComponentBase[*StepLayout]
	label       lang.Text
	description lang.Text
	icon        icon.Icon
	columns     schema.Grid
	components  []schema.Component
}

// Step returns a step labelled label.
func Step(label lang.Text) *StepLayout {
	l := &StepLayout{label: label, columns: columns(1)}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Description sets the text under the step's label.
func (l *StepLayout) Description(text lang.Text) *StepLayout {
	l.description = text

	return l
}

// Icon shows an icon in the step's marker.
func (l *StepLayout) Icon(i icon.Icon) *StepLayout {
	l.icon = i

	return l
}

// Columns sets the number of grid columns on wide screens.
func (l *StepLayout) Columns(n int) *StepLayout {
	l.columns = columns(n)

	return l
}

// Schema sets the step's components.
func (l *StepLayout) Schema(components ...schema.Component) *StepLayout {
	l.components = components

	return l
}

// Components returns the step's components.
func (l *StepLayout) Components() []schema.Component { return l.components }

// ID returns the step's node ID.
func (l *StepLayout) ID(at schema.Location) string { return at.LayoutID("step", string(l.label)) }

// Node renders the step and its components.
func (l *StepLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:   id,
		Type: "layout.step",
		Props: wire.StepProps{
			Label:       string(l.label),
			Description: string(l.description),
			Icon:        string(l.icon),
			Columns:     l.columns,
		},
		Children: nodes,
	}, nil
}
