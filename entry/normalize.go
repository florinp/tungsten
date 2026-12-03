package entry

import (
	"encoding/json/v2"
	"time"
)

// normalize gives a value computed in Go the JSON shape the record's state
// has, so entries format both alike: numbers become float64, times
// RFC 3339 text, and slices and structs lists and maps.
func normalize(v any) any {
	switch x := v.(type) {
	case nil, string, bool, float64:
		return v
	case time.Time:
		return x.UTC().Format(time.RFC3339Nano)
	case *time.Time:
		if x == nil {
			return nil
		}
		return x.UTC().Format(time.RFC3339Nano)
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if err := json.Unmarshal(encoded, &out); err != nil {
		return v
	}

	return out
}
