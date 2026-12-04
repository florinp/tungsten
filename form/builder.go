package form

import (
	"context"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// BuilderField edits a list of content blocks, each of a kind with its own
// fields, such as headings, paragraphs and images in a page body. Its value
// is a list of {"type": <block name>, "data": {...}}, such as a db.JSON
// column. Blocks are added, removed, moved and cloned in the browser
// without a request. Each block's fields are validated where they sit, with
// errors such as "content.2.data.title", and their conditions read paths
// inside the block's data unless they start with "/".
//
// Its UI is the opt-in registry item "builder" (laravel tungsten:install
// --with builder).
type BuilderField struct {
	FieldBase[*BuilderField]
	blocks      []*BuilderBlock
	minItems    int
	maxItems    int
	addable     bool
	deletable   bool
	reorderable bool
	cloneable   bool
	collapsible bool
	collapsed   bool
	addLabel    lang.Text
}

// Builder returns a builder bound to the state path name. Its create-form
// value is an empty list.
func Builder(name string) *BuilderField {
	f := &BuilderField{addable: true, deletable: true, reorderable: true}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = []any{}

	return f
}

// Blocks sets the kinds of block the builder offers, in the order its
// picker lists them.
func (f *BuilderField) Blocks(blocks ...*BuilderBlock) *BuilderField {
	f.blocks = blocks

	return f
}

// MinItems requires at least n blocks.
func (f *BuilderField) MinItems(n int) *BuilderField {
	f.minItems = n

	return f
}

// MaxItems allows at most n blocks.
func (f *BuilderField) MaxItems(n int) *BuilderField {
	f.maxItems = n

	return f
}

// Addable sets whether the user may add blocks.
func (f *BuilderField) Addable(on bool) *BuilderField {
	f.addable = on

	return f
}

// Deletable sets whether the user may delete blocks.
func (f *BuilderField) Deletable(on bool) *BuilderField {
	f.deletable = on

	return f
}

// Reorderable sets whether the user may move blocks.
func (f *BuilderField) Reorderable(on bool) *BuilderField {
	f.reorderable = on

	return f
}

// Cloneable lets the user duplicate a block.
func (f *BuilderField) Cloneable() *BuilderField {
	f.cloneable = true

	return f
}

// Collapsible lets the user fold blocks away.
func (f *BuilderField) Collapsible() *BuilderField {
	f.collapsible = true

	return f
}

// Collapsed makes the blocks collapsible and starts the saved ones folded.
func (f *BuilderField) Collapsed() *BuilderField {
	f.collapsible = true
	f.collapsed = true

	return f
}

// AddLabel sets the label of the button that adds a block.
func (f *BuilderField) AddLabel(label lang.Text) *BuilderField {
	f.addLabel = label

	return f
}

// ItemBlocks returns the builder's blocks with their components.
func (f *BuilderField) ItemBlocks() []schema.Block {
	out := make([]schema.Block, len(f.blocks))
	for i, b := range f.blocks {
		out[i] = schema.Block{Name: b.name, Components: b.components}
	}

	return out
}

func (f *BuilderField) typeRules(schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.List, blockRule{f}}
	if f.minItems > 0 {
		rules = append(rules, rule.Min(f.minItems))
	}
	if f.maxItems > 0 {
		rules = append(rules, rule.Max(f.maxItems))
	}

	return rules
}

// Node renders the builder, with one "builder.block" child per block.
func (f *BuilderField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := f.ID(at)
	children := make([]wire.Node, 0, len(f.blocks))
	for _, b := range f.blocks {
		bat := at.Block(id, f.name, b.name)
		fields, err := schema.RenderAll(c, bat, b.components)
		if err != nil {
			return wire.Node{}, err
		}
		label := b.label
		if label == "" {
			label = lang.Text(schema.Headline(b.name))
		}
		children = append(children, wire.Node{
			ID:   bat.Parent,
			Type: "builder.block",
			Props: wire.BuilderBlockProps{
				Name:      b.name,
				Label:     string(label),
				Icon:      string(b.icon),
				ItemLabel: b.itemLabel,
				MaxItems:  b.maxItems,
				Columns:   b.columns,
			},
			Children: fields,
		})
	}
	addLabel := f.addLabel
	if addLabel == "" {
		addLabel = lang.Key("forms.builder.add")
	}

	node := f.node(at, "field.builder", wire.BuilderProps{
		FieldProps:  f.props(at),
		MinItems:    f.minItems,
		MaxItems:    f.maxItems,
		Addable:     f.addable,
		Deletable:   f.deletable,
		Reorderable: f.reorderable,
		Cloneable:   f.cloneable,
		Collapsible: f.collapsible,
		Collapsed:   f.collapsed,
		AddLabel:    string(addLabel),
	})
	node.Children = children

	return node, nil
}

// BuilderBlock is one kind of block in a builder: a name stored in each
// item's "type", and the fields of its data.
type BuilderBlock struct {
	name       string
	label      lang.Text
	icon       icon.Icon
	itemLabel  string
	maxItems   int
	components []schema.Component
	columns    schema.Grid
}

// Block returns a block named name, such as "heading". The name is stored
// in the data, so changing it later orphans saved blocks.
func Block(name string) *BuilderBlock {
	return &BuilderBlock{name: name, columns: schema.Grid{Default: 1}}
}

// Label sets the block's label in the picker and on each block. The
// default is the name in words.
func (b *BuilderBlock) Label(label lang.Text) *BuilderBlock {
	b.label = label

	return b
}

// Icon sets the block's icon in the picker and on each block.
func (b *BuilderBlock) Icon(i icon.Icon) *BuilderBlock {
	b.icon = i

	return b
}

// ItemLabel titles each block with the value at path inside its data,
// after the block's label.
func (b *BuilderBlock) ItemLabel(path string) *BuilderBlock {
	b.itemLabel = path

	return b
}

// MaxItems allows at most n blocks of this kind in the builder.
func (b *BuilderBlock) MaxItems(n int) *BuilderBlock {
	b.maxItems = n

	return b
}

// Schema sets the block's fields. Their names are paths inside the block's
// data.
func (b *BuilderBlock) Schema(components ...schema.Component) *BuilderBlock {
	b.components = components

	return b
}

// Grid lays the block's fields out in n columns.
func (b *BuilderBlock) Grid(n int) *BuilderBlock {
	b.columns = schema.Grid{Default: 1, MD: n}

	return b
}

// blockRule checks that every item is a block the builder offers, with
// data that is an object, and no more blocks of a kind than it allows.
type blockRule struct{ f *BuilderField }

func (r blockRule) Validate(ctx context.Context, field validation.Field) error {
	list, ok := field.Value.([]any)
	if !ok {
		return nil
	}
	counts := map[string]int{}
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return &validation.Failure{Rule: "in"}
		}
		if data, has := m["data"]; has && data != nil {
			if _, ok := data.(map[string]any); !ok {
				return &validation.Failure{Rule: "in"}
			}
		}
		name, _ := m["type"].(string)
		var block *BuilderBlock
		for _, b := range r.f.blocks {
			if b.name == name {
				block = b
			}
		}
		if block == nil {
			return &validation.Failure{Rule: "in"}
		}
		counts[name]++
		if block.maxItems > 0 && counts[name] > block.maxItems {
			label := block.label
			if label == "" {
				label = lang.Text(schema.Headline(block.name))
			}
			return &validation.Failure{Rule: "builder.max-blocks", Message: lang.T(ctx, "forms.builder.max-blocks", lang.Args{
				"max":   strconv.Itoa(block.maxItems),
				"block": label.Resolve(ctx),
			})}
		}
	}

	return nil
}
