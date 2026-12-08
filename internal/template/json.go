package template

import (
	"bytes"
	"encoding/json"
	"reflect"
)

// MarshalJSON renders v with two-space indentation and without HTML escaping, so
// generated files stay readable and diffable.
func MarshalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EqualJSON compares two JSON documents by value. A field that is absent and a
// field that is spelled out as null or [] counts as equal: generated files omit
// empty values that an older dump wrote explicitly.
func EqualJSON(a, b []byte) (bool, error) {
	var av, bv any
	if err := json.Unmarshal(a, &av); err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, &bv); err != nil {
		return false, err
	}
	return reflect.DeepEqual(normalise(av), normalise(bv)), nil
}

func normalise(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if n := normalise(x); n != nil {
				t[k] = n
			} else {
				delete(t, k)
			}
		}
		if len(t) == 0 {
			return nil
		}
		return t
	case []any:
		if len(t) == 0 {
			return nil
		}
		for i := range t {
			t[i] = normalise(t[i])
		}
		return t
	default:
		return v
	}
}
