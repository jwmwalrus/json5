package json5

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// Marshal converts an interface{} into a JSON5 string.
func Marshal(value any) ([]byte, error) {
	return marshalValue(value, "", 0)
}

// MarshalIndent converts an interface{} into a JSON5 string with indentation.
func MarshalIndent(value any, prefix, indent string) ([]byte, error) {
	bv, err := marshalValue(value, indent, 0)
	if err != nil {
		return nil, err
	}
	return applyPrefix(bv, prefix), nil
}

// marshalValue recursively converts a Go value into a JSON5 string.
func marshalValue(value any, indent string, depth int) ([]byte, error) {
	switch rv := reflect.ValueOf(value); rv.Kind() {
	case reflect.Invalid:
		return []byte(`null`), nil
	case reflect.Bool:
		if rv.Bool() {
			return []byte(`true`), nil
		}
		return []byte(`false`), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return []byte(fmt.Sprintf("%v", rv.Int())), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return []byte(fmt.Sprintf("%v", rv.Uint())), nil
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		if math.IsInf(f, 1) {
			return []byte(`Infinity`), nil
		} else if math.IsInf(f, -1) {
			return []byte(`-Infinity`), nil
		} else if math.IsNaN(f) {
			return []byte(`NaN`), nil
		}
		return []byte(fmt.Sprintf("%v", f)), nil
	case reflect.String:
		return marshalString(rv.String()), nil
	case reflect.Slice:
		if rv.IsNil() {
			return []byte(`null`), nil
		}
		return marshalArray(rv, indent, depth)
	case reflect.Map:
		if rv.IsNil() {
			return []byte(`null`), nil
		}
		return marshalMap(rv, indent, depth)
	case reflect.Interface, reflect.Pointer:
		if rv.IsNil() {
			return []byte(`null`), nil
		}
		return marshalValue(rv.Elem().Interface(), indent, depth)
	case reflect.Struct:
		return marshalStruct(&rv, indent, depth)
	default:
		// Unhandled types
		return []byte(``), fmt.Errorf("unsupported type: %v", rv.Type())
	}
}

// marshalString handles string values and escapes necessary characters.
// Escapes backslash, double quote, and all JSON5 control characters:
// \n, \r, \t, \b, \f, \v, and \0 (null byte).
func marshalString(s string) []byte {
	var buf bytes.Buffer
	buf.WriteRune('"')
	for _, r := range s {
		switch r {
		case '\\':
			buf.WriteString("\\\\")
		case '"':
			buf.WriteString("\\\"")
		case '\n':
			buf.WriteString("\\n")
		case '\r':
			buf.WriteString("\\r")
		case '\t':
			buf.WriteString("\\t")
		case '\b':
			buf.WriteString("\\b")
		case '\f':
			buf.WriteString("\\f")
		case '\v':
			buf.WriteString("\\v")
		case 0:
			buf.WriteString("\\0")
		default:
			buf.WriteRune(r)
		}
	}
	buf.WriteRune('"')
	return buf.Bytes()
}

// marshalArray handles slices of interface{} and converts them into JSON5 arrays.
func marshalArray(rv reflect.Value, indent string, depth int) ([]byte, error) {
	if rv.Len() == 0 {
		return []byte(`[]`), nil
	}

	var buf bytes.Buffer
	compact := indent == ""
	buf.WriteRune('[')

	for i := range rv.Len() {
		item := rv.Index(i)
		var itemBytes []byte
		if item.Kind() != reflect.Invalid {
			var err error
			itemBytes, err = marshalValue(item.Interface(), indent, depth+1)
			if err != nil {
				return []byte(``), err
			}
		} else {
			itemBytes = []byte("null")
		}

		if compact {
			if i > 0 {
				buf.WriteString(", ")
			}
			buf.WriteString(string(itemBytes))
		} else {
			buf.WriteRune('\n')
			buf.WriteString(strings.Repeat(indent, depth+1))
			buf.WriteString(string(itemBytes))
			buf.WriteRune(',')
		}
	}

	if !compact {
		buf.WriteRune('\n')
		buf.WriteString(strings.Repeat(indent, depth))
	}
	buf.WriteRune(']')
	return buf.Bytes(), nil
}

// marshalMap handles maps and converts them into JSON5 objects.
func marshalMap(rv reflect.Value, indent string, depth int) ([]byte, error) {
	if rv.Len() == 0 {
		return []byte(`{}`), nil
	}

	var buf bytes.Buffer
	compact := indent == ""
	buf.WriteRune('{')

	keys := rv.MapKeys()
	for i := range keys {
		if keys[i].Kind() != reflect.String {
			return []byte(``), errors.New("non-string map key(s) are unsupported")
		}
	}

	sort.Slice(keys, func(i, j int) bool {
		return keys[i].String() < keys[j].String()
	})

	for i, key := range keys {
		value := rv.MapIndex(key)
		keyStr := marshalKey(key.String())

		var valueBytes []byte
		if value.Kind() != reflect.Invalid {
			var err error
			valueBytes, err = marshalValue(value.Interface(), indent, depth+1)
			if err != nil {
				return []byte(``), err
			}
		} else {
			valueBytes = []byte("null")
		}

		if compact {
			if i > 0 {
				buf.WriteString(", ")
			}
			buf.WriteString(keyStr)
			buf.WriteString(": ")
			buf.WriteString(string(valueBytes))
		} else {
			buf.WriteRune('\n')
			buf.WriteString(strings.Repeat(indent, depth+1))
			buf.WriteString(keyStr)
			buf.WriteString(": ")
			buf.WriteString(string(valueBytes))
			buf.WriteRune(',')
		}
	}

	if !compact {
		buf.WriteRune('\n')
		buf.WriteString(strings.Repeat(indent, depth))
	}
	buf.WriteRune('}')
	return buf.Bytes(), nil
}

// marshalStruct handles structs and converts them into JSON5 objects.
func marshalStruct(rv *reflect.Value, indent string, depth int) ([]byte, error) {
	if rv.NumField() == 0 {
		return []byte(`{}`), nil
	}

	var buf bytes.Buffer
	compact := indent == ""
	buf.WriteRune('{')

	i := -1
	for field, value := range rv.Fields() {
		if !field.IsExported() {
			continue
		}

		var tags []string
		tagStr := field.Tag.Get("json")
		if tagStr != "" {
			tags = strings.Split(tagStr, ",")
		} else {
			tags = []string{field.Name}
		}

		key := tags[0]
		if len(tags) == 1 && key == "-" {
			continue
		}

		i++
		keyStr := marshalKey(key)

		valueBytes, err := marshalValue(value.Interface(), indent, depth+1)
		if err != nil {
			return []byte(``), err
		}

		if compact {
			if i > 0 {
				buf.WriteString(", ")
			}
			buf.WriteString(keyStr)
			buf.WriteString(": ")
			buf.WriteString(string(valueBytes))
		} else {
			buf.WriteRune('\n')
			buf.WriteString(strings.Repeat(indent, depth+1))
			buf.WriteString(keyStr)
			buf.WriteString(": ")
			buf.WriteString(string(valueBytes))
			buf.WriteRune(',')
		}
	}

	if !compact {
		buf.WriteRune('\n')
		buf.WriteString(strings.Repeat(indent, depth))
	}
	buf.WriteRune('}')
	return buf.Bytes(), nil
}

// marshalKey checks if a key can be unquoted in JSON5 (simple identifier) or must be quoted.
func marshalKey(key string) string {
	// Check if the key can be unquoted (simple identifier rules for JSON5)
	if isSimpleIdentifier(key) {
		return key
	}
	// Otherwise, quote the key
	return strconv.Quote(key)
}

// applyPrefix preppends the prefix to evey line in the JSON5 output.
func applyPrefix(bv []byte, prefix string) []byte {
	if prefix == "" {
		return bv
	}

	// Apply prefix to each line after the first, matching encoding/json behaviour.
	lines := splitLines(string(bv))
	for i := 1; i < len(lines); i++ {
		lines[i] = prefix + lines[i]
	}
	return []byte(joinLines(lines))
}

// splitLines splits s on newline boundaries, keeping the newlines at the end of each segment.
func splitLines(s string) []string {
	var lines []string
	for {
		i := 0
		for i < len(s) && s[i] != '\n' {
			i++
		}
		if i < len(s) {
			lines = append(lines, s[:i+1])
			s = s[i+1:]
		} else {
			lines = append(lines, s)
			break
		}
	}
	return lines
}

// joinLines concatenates the line segments back into a single string.
func joinLines(lines []string) string {
	n := 0
	for _, l := range lines {
		n += len(l)
	}
	buf := make([]byte, 0, n)
	for _, l := range lines {
		buf = append(buf, l...)
	}
	return string(buf)
}

// isSimpleIdentifier checks if a string qualifies as a simple identifier (unquoted in JSON5).
func isSimpleIdentifier(key string) bool {
	if len(key) == 0 {
		return false
	}
	for i, ch := range key {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || ch == '$' || (i > 0 && ch >= '0' && ch <= '9')) {
			return false
		}
	}
	return true
}
