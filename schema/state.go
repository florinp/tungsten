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

// Time returns the value at path parsed as an RFC 3339 time.
func (s State) Time(path string) (time.Time, bool) {
	text := s.String(path)
	if text == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, text)

	return t, err == nil
}

// Set writes value at a top-level path.
func (s State) Set(path string, value any) {
	s[path] = value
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
