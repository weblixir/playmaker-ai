package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// objectPairs returns the members of a JSON object or array as ordered
// key/value pairs. Object keys are sorted; array keys are their indices.
func objectPairs(v any) ([]keyValuePair, bool) {

	switch t := v.(type) {
	case string:
		return []keyValuePair{{"0", t}}, true

	case map[string]any:
		out := make([]keyValuePair, 0, len(t))
		for _, k := range slices.Sorted(maps.Keys(t)) {
			out = append(out, keyValuePair{k, t[k]})
		}
		return out, true

	case []any:
		out := make([]keyValuePair, 0, len(t))
		for i, item := range t {
			out = append(out, keyValuePair{strconv.Itoa(i), item})
		}
		return out, true
	}

	return nil, false
}

// omitNulls returns v with every object property whose value is null removed,
// recursively. Array elements are left untouched, since dropping one would
// shift the indices of the rest.
func omitNulls(value any) any {
	switch t := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if val != nil {
				out[k] = omitNulls(val)
			}
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = omitNulls(val)
		}
		return out
	}
	return value
}

// JSON.stringify
func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// scalar renders a JSON value (like JavaScript's implicit string coercion)
func scalar(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return number(t)
	case string:
		return t
	case []any:
		parts := make([]string, len(t))
		for i, item := range t {
			parts[i] = scalar(item)
		}
		return strings.Join(parts, ",")
	case map[string]any:
		return "[object Object]"
	}
	return "null"
}

func number(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return strconv.FormatFloat(f, 'e', -1, 64)
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t != ""
	default:
		return true // objects and arrays are always truthy
	}
}

func or(value, defaultValue any) any {
	if truthy(value) {
		return value
	}
	return defaultValue
}

// line renders one "- `<key>`: ..." entry.
func line(key, value string) string {
	return fmt.Sprintf("- `%s`: %s", key, value)
}
