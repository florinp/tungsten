package schema

import (
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// State is form state: a JSON-shaped map keyed by state path. Its getters
// never panic; a missing or mistyped value reads as the zero value.
type State map[string]any

// Path returns the value at a dotted path, such as "author.name".
func (s State) Path(path string) (any, bool) {
	var cur any = map[string]any(s)
	for part := range strings.SplitSeq(path, ".") {
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[part]
			if !ok {
				return nil, false
			}
			cur = v
		case State:
			v, ok := node[part]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			cur = node[i]
		default:
			return nil, false
		}
	}

	return cur, true
}

// String returns the value at path as text.
func (s State) String(path string) string {
	v, ok := s.Path(path)
	if !ok || v == nil {
		return ""
	}
	if text, ok := v.(string); ok {
		return text
	}

	return fmt.Sprint(v)
}

// Int returns the value at path as an integer.
func (s State) Int(path string) int64 {
	switch v, _ := s.Path(path); n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
	}

	return 0
}

// Bool returns the value at path as a boolean.
func (s State) Bool(path string) bool {
	switch v, _ := s.Path(path); b := v.(type) {
	case bool:
		return b
	case string:
		parsed, _ := strconv.ParseBool(b)
		return parsed
	}

	return false
}

// Time returns the value at path parsed as an RFC 3339 time, or as a date
// such as "2026-12-03", which is midnight UTC.
func (s State) Time(path string) (time.Time, bool) {
	text := s.String(path)
	if text == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, text)
	if err != nil {
		t, err = time.Parse(time.DateOnly, text)
	}

	return t, err == nil
}

// Float returns the value at path as a number.
func (s State) Float(path string) float64 {
	switch v, _ := s.Path(path); n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f
	}

	return 0
}

// Strings returns the value at path as a list of strings, such as the
// values of a checkbox list. Items that are not text are left out.
func (s State) Strings(path string) []string {
	v, _ := s.Path(path)
	switch list := v.(type) {
	case []string:
		return list
	case []any:
		out := make([]string, 0, len(list))
		for _, item := range list {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	}

	return nil
}

// Set writes value at a dotted path, such as "items.0.name", creating the
// objects on the way. A list index must already exist: Set does not grow
// lists, and writes nothing when the index is out of range.
func (s State) Set(path string, value any) {
	parts := strings.Split(path, ".")
	var cur any = map[string]any(s)
	for i, part := range parts {
		last := i == len(parts)-1
		if state, ok := cur.(State); ok {
			cur = map[string]any(state)
		}
		switch node := cur.(type) {
		case map[string]any:
			if last {
				node[part] = value
				return
			}
			next, ok := node[part]
			if !ok || !container(next) {
				next = map[string]any{}
				node[part] = next
			}
			cur = next
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return
			}
			if last {
				node[index] = value
				return
			}
			if !container(node[index]) {
				node[index] = map[string]any{}
			}
			cur = node[index]
		default:
			return
		}
	}
}

func container(v any) bool {
	switch v.(type) {
	case map[string]any, State, []any:
		return true
	}

	return false
}

// Decode decodes the value at path into T through JSON.
func Decode[T any](s State, path string) (T, error) {
	var out T
	v, ok := s.Path(path)
	if !ok {
		return out, fmt.Errorf("schema: no state at %q", path)
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(encoded, &out)

	return out, err
}
