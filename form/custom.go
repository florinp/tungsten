package form

import (
	"encoding/json/v2"
	"fmt"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// CustomField is a field drawn by a React component the app registers in
// resources/js/tungsten.tsx under key. The component receives the same
// FieldProps as built-in fields, so errors, dirty tracking, conditions and
// Live work unchanged.
type CustomField struct {
	FieldBase[*CustomField]
	key   string
	extra any
}

// Custom returns a field drawn by the component registered as key, such as
// "app.rating", bound to the state path name.
func Custom(key, name string) *CustomField {
	f := &CustomField{key: key}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Props passes props to the component: a struct or map that encodes to a
// JSON object. They are merged with the field's own props (label,
// required, ...), which win on a clash.
func (f *CustomField) Props(props any) *CustomField {
	f.extra = props

	return f
}

// Node renders the field.
func (f *CustomField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	merged := map[string]any{}
	if f.extra != nil {
		encoded, err := json.Marshal(f.extra)
		if err == nil {
			err = json.Unmarshal(encoded, &merged)
		}
		if err != nil {
			return wire.Node{}, fmt.Errorf("form: the props of custom field %s don't encode as a JSON object: %w", f.name, err)
		}
	}
	own, err := json.Marshal(f.props(at))
	if err == nil {
		err = json.Unmarshal(own, &merged)
	}
	if err != nil {
		return wire.Node{}, err
	}

	node := f.node(at, "custom", merged)
	node.Component = f.key

	return node, nil
}
