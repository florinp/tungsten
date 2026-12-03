package form

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// HiddenField holds a value the user does not see, sent with the form.
type HiddenField struct {
	FieldBase[*HiddenField]
}

// Hidden returns a hidden field bound to the state path name. Its value
// comes from the browser like any other field's, so validate it as if the
// user had typed it.
func Hidden(name string) *HiddenField {
	f := &HiddenField{}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Node renders the field.
func (f *HiddenField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.hidden", wire.HiddenProps{FieldProps: f.props(at)}), nil
}
