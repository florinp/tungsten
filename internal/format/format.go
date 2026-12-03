// Package format turns record state into display text, on the server, for
// table cells and infolist entries alike (subsystems/infolists.md).
package format

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/florinp/tungsten/lang"
)

// Text returns value as display text in the locale of ctx: booleans as
// "Yes" and "No", numbers without trailing zeros, and lists joined with
// commas.
func Text(ctx context.Context, value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return lang.T(ctx, "tables.yes")
		}
		return lang.T(ctx, "tables.no")
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = Text(ctx, item)
		}
		return strings.Join(parts, ", ")
	}

	return fmt.Sprint(value)
}

// Pluck returns the value at a dotted path in JSON-shaped state. A path
// through a list, such as "tags.name" over a list of tags, gives the list
// of the items' values.
func Pluck(v any, path string) any {
	if path == "" {
		return v
	}

	return pluck(v, strings.Split(path, "."))
}

func pluck(v any, parts []string) any {
	if len(parts) == 0 {
		return v
	}
	switch x := v.(type) {
	case map[string]any:
		return pluck(x[parts[0]], parts[1:])
	case []any:
		if i, err := strconv.Atoi(parts[0]); err == nil {
			if i < 0 || i >= len(x) {
				return nil
			}
			return pluck(x[i], parts[1:])
		}
		out := make([]any, 0, len(x))
		for _, item := range x {
			if value := pluck(item, parts); value != nil {
				out = append(out, value)
			}
		}
		return out
	}

	return nil
}

// Truthy reports whether a JSON value counts as true: true, a number other
// than 0, or text other than "", "0" and "false".
func Truthy(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case string:
		return v != "" && v != "0" && v != "false"
	}

	return false
}

// ParseTime reads a time from its JSON form: an RFC 3339 timestamp or a
// date such as "2026-12-03".
func ParseTime(value any) (time.Time, bool) {
	s, ok := value.(string)
	if !ok || s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly, time.DateTime} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}

// Since describes how long before now at is, such as "3 days ago", or how
// long after, such as "in 2 hours", in the locale of ctx.
func Since(ctx context.Context, at, now time.Time) string {
	d := now.Sub(at)
	future := d < 0
	if future {
		d = -d
	}
	var n int
	var unit string
	switch {
	case d < time.Minute:
		return lang.T(ctx, "tables.since.now")
	case d < time.Hour:
		n, unit = int(d/time.Minute), "minutes"
	case d < 24*time.Hour:
		n, unit = int(d/time.Hour), "hours"
	case d < 30*24*time.Hour:
		n, unit = int(d/(24*time.Hour)), "days"
	case d < 365*24*time.Hour:
		n, unit = int(d/(30*24*time.Hour)), "months"
	default:
		n, unit = int(d/(365*24*time.Hour)), "years"
	}
	span := lang.Choice(ctx, "tables.since."+unit, n)
	if future {
		return lang.T(ctx, "tables.since.future", lang.Args{"time": span})
	}

	return lang.T(ctx, "tables.since.past", lang.Args{"time": span})
}
