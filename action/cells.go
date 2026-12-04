package action

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/schema"
)

// An import fills form fields from CSV cells. This file is the one place
// that knows which field types a cell can fill and how: a new field type
// that takes a list, a boolean or no text at all is added here.

// cellKind is how a CSV cell fills a form field.
type cellKind int

const (
	// cellText is the text, or a number or boolean when the record's
	// column is one.
	cellText cellKind = iota
	// cellNone marks fields a cell can't fill.
	cellNone
	// cellList is a comma-separated list of values.
	cellList
	// cellBool is a boolean, or the text when it isn't one.
	cellBool
)

func cellKindOf(f schema.Field) cellKind {
	switch f := f.(type) {
	case *form.FileUploadField, *form.RepeaterField, *form.KeyValueField, *form.HiddenField, *form.CustomField:
		return cellNone
	case *form.TagsInputField, *form.CheckboxListField:
		return cellList
	case *form.SelectField:
		if f.IsMultiple() {
			return cellList
		}
	case *form.ToggleField, *form.CheckboxField:
		return cellBool
	}

	return cellText
}

// fromText reports whether a CSV cell can fill f: not a file, a repeater,
// a key-value list or a hidden field.
func fromText(f schema.Field) bool { return cellKindOf(f) != cellNone }

// CellValue converts a CSV cell to the state of the form field f: a list
// for a field that holds several values, a boolean for a toggle or
// checkbox, a number or boolean when column, the type of the record's
// struct field (nil if none), is one, and else the text.
func CellValue(f schema.Field, cell string, column reflect.Type) any {
	switch cellKindOf(f) {
	case cellList:
		return splitList(cell)
	case cellBool:
		if b, ok := parseBool(cell); ok {
			return b
		}
		return cell
	}
	if column == nil {
		return cell
	}
	for column.Kind() == reflect.Pointer {
		column = column.Elem()
	}
	switch column.Kind() {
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
