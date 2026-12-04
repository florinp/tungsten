package table

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// nested reads the query-string parameters under root, such as
// filters[status]=draft, filters[tags][]=a and filters[range][from]=x, into
// a tree of maps, strings and lists of strings. Indexes such as [0] are
// read as list items in order, so both of qs's array formats work.
func nested(values url.Values, root string) (map[string]any, bool) {
	out := map[string]any{}
	ok := true
	keys := make([]string, 0, len(values))
	for key := range values {
		if strings.HasPrefix(key, root+"[") {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, compareKeys)
	for _, key := range keys {
		path, valid := segments(strings.TrimPrefix(key, root))
		if !valid || len(path) == 0 || path[0] == "" {
			ok = false
			continue
		}
		for _, value := range values[key] {
			if !insert(out, path, value) {
				ok = false
			}
		}
	}

	return out, ok
}

// compareKeys orders keys so that numeric indexes sort by number.
func compareKeys(a, b string) int {
	pa, _ := segments(a[strings.IndexByte(a, '['):])
	pb, _ := segments(b[strings.IndexByte(b, '['):])
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, ea := strconv.Atoi(pa[i])
		nb, eb := strconv.Atoi(pb[i])
		switch {
		case ea == nil && eb == nil && na != nb:
			return na - nb
		case pa[i] != pb[i]:
			return strings.Compare(pa[i], pb[i])
		}
	}

	return len(pa) - len(pb)
}

// segments splits "[a][b][]" into "a", "b" and "".
func segments(s string) ([]string, bool) {
	var out []string
	for s != "" {
		if s[0] != '[' {
			return nil, false
		}
		end := strings.IndexByte(s, ']')
		if end < 0 {
			return nil, false
		}
		out = append(out, s[1:end])
		s = s[end+1:]
	}

	return out, true
}

// insert sets value at path in node. A last segment that is "" or a
// number appends to a list.
func insert(node map[string]any, path []string, value string) bool {
	key := path[0]
	if len(path) == 1 {
		node[key] = value
		return true
	}
	if list(path[1]) && len(path) == 2 {
		items, ok := node[key].([]any)
		if !ok && node[key] != nil {
			return false
		}
		node[key] = append(items, value)
		return true
	}
	child, ok := node[key].(map[string]any)
	if !ok {
		if node[key] != nil {
			return false
		}
		child = map[string]any{}
		node[key] = child
	}

	return insert(child, path[1:], value)
}

func list(segment string) bool {
	if segment == "" {
		return true
	}
	_, err := strconv.Atoi(segment)

	return err == nil
}

// Params are the query-string parameters a table reads.
var params = []string{"page", "per_page", "sort", "search", "tab", "cols", "group", "reorder"}

// HasParams reports whether values hold any of the table's parameters.
func HasParams(values url.Values) bool {
	for key := range values {
		if slices.Contains(params, key) || strings.HasPrefix(key, "filters[") || strings.HasPrefix(key, "search_cols[") {
			return true
		}
	}

	return false
}

// Params returns the table's parameters in values, without the others.
func Params(values url.Values) url.Values {
	out := url.Values{}
	for key, v := range values {
		if slices.Contains(params, key) || strings.HasPrefix(key, "filters[") || strings.HasPrefix(key, "search_cols[") {
			out[key] = v
		}
	}

	return out
}

// Unprefixed returns the parameters in values that start with prefix,
// without it.
func Unprefixed(values url.Values, prefix string) url.Values {
	out := url.Values{}
	for key, v := range values {
		if rest, ok := strings.CutPrefix(key, prefix); ok {
			out[rest] = v
		}
	}

	return out
}
