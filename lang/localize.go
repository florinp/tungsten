package lang

import (
	"context"
	"reflect"
)

// Localize returns v with every Text made by Key, Trans or Lower resolved for the
// locale in ctx, wherever it sits: in struct fields, slices, maps and
// interface values. The parts of v that hold none are shared, not copied.
// The panel runs it over everything it sends to the browser, so builders
// can keep labels as they were given.
func Localize[V any](ctx context.Context, v V) V {
	out, changed := localize(ctx, reflect.ValueOf(&v).Elem())
	if !changed {
		return v
	}

	return out.Interface().(V)
}

func localize(ctx context.Context, v reflect.Value) (reflect.Value, bool) {
	switch v.Kind() {
	case reflect.String:
		s := v.String()
		if !marked(s) {
			return v, false
		}
		out := reflect.New(v.Type()).Elem()
		out.SetString(Resolve(ctx, s))
		return out, true

	case reflect.Pointer:
		if v.IsNil() {
			return v, false
		}
		elem, changed := localize(ctx, v.Elem())
		if !changed {
			return v, false
		}
		out := reflect.New(v.Type().Elem())
		out.Elem().Set(elem)
		return out, true

	case reflect.Interface:
		if v.IsNil() {
			return v, false
		}
		inner, changed := localize(ctx, v.Elem())
		if !changed {
			return v, false
		}
		out := reflect.New(v.Type()).Elem()
		out.Set(inner)
		return out, true

	case reflect.Struct:
		var out reflect.Value
		for i := range v.NumField() {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			field, changed := localize(ctx, v.Field(i))
			if !changed {
				continue
			}
			if !out.IsValid() {
				out = reflect.New(v.Type()).Elem()
				out.Set(v)
			}
			out.Field(i).Set(field)
		}
		if !out.IsValid() {
			return v, false
		}
		return out, true

	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return v, false
		}
		var out reflect.Value
		for i := range v.Len() {
			item, changed := localize(ctx, v.Index(i))
			if !changed {
				continue
			}
			if !out.IsValid() {
				if v.Kind() == reflect.Slice {
					out = reflect.MakeSlice(v.Type(), v.Len(), v.Len())
					reflect.Copy(out, v)
				} else {
					out = reflect.New(v.Type()).Elem()
					out.Set(v)
				}
			}
			out.Index(i).Set(item)
		}
		if !out.IsValid() {
			return v, false
		}
		return out, true

	case reflect.Map:
		if v.IsNil() {
			return v, false
		}
		var out reflect.Value
		iter := v.MapRange()
		for iter.Next() {
			value, changed := localize(ctx, iter.Value())
			if !changed {
				continue
			}
			if !out.IsValid() {
				out = reflect.MakeMapWithSize(v.Type(), v.Len())
				all := v.MapRange()
				for all.Next() {
					out.SetMapIndex(all.Key(), all.Value())
				}
			}
			out.SetMapIndex(iter.Key(), value)
		}
		if !out.IsValid() {
			return v, false
		}
		return out, true
	}

	return v, false
}
