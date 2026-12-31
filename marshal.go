package json5

import (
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

// marshalValue recursively converts a Go value into a JSON5 string
func marshalValue(value any, indent string, depth int) ([]byte, error) {
	switch v := value.(type) {
	case nil:
		return []byte(`null`), nil
	case bool:
		if v {
			return []byte(`true`), nil
		}
		return []byte(`false`), nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return []byte(fmt.Sprintf("%v", v)), nil
	case float32:
		f := float64(v)
		if math.IsInf(f, 1) {
			return []byte(`Infinity`), nil
		} else if math.IsInf(f, -1) {
			return []byte(`-Infinity`), nil
		} else if math.IsNaN(f) {
			return []byte(`NaN`), nil
		}
		return []byte(fmt.Sprintf("%v", v)), nil
	case float64:
		if math.IsInf(v, 1) {
			return []byte(`Infinity`), nil
		} else if math.IsInf(v, -1) {
			return []byte(`-Infinity`), nil
		} else if math.IsNaN(v) {
			return []byte(`NaN`), nil
		}
		return []byte(fmt.Sprintf("%v", v)), nil
	case string:
		return marshalString(v), nil
	case []any:
		return marshalArray(v, indent, depth)
	case map[string]any:
		return marshalObject(v, indent, depth)
	default:
		// Handle other types if needed (custom types, etc.)
		return []byte(``), fmt.Errorf("unsupported type: %v", reflect.TypeOf(value))
	}
}

// marshalString handles string values and escapes necessary characters.
// Escapes backslash, double quote, and all JSON5 control characters:
// \n, \r, \t, \b, \f, \v, and \0 (null byte).
func marshalString(s string) []byte {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			sb.WriteString("\\\\")
		case '"':
			sb.WriteString("\\\"")
		case '\n':
			sb.WriteString("\\n")
		case '\r':
			sb.WriteString("\\r")
		case '\t':
			sb.WriteString("\\t")
		case '\b':
			sb.WriteString("\\b")
		case '\f':
			sb.WriteString("\\f")
		case '\v':
			sb.WriteString("\\v")
		case 0:
			sb.WriteString("\\0")
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return []byte(sb.String())
}

// marshalArray handles slices of interface{} and converts them into JSON5 arrays
func marshalArray(array []any, indent string, depth int) ([]byte, error) {
	if len(array) == 0 {
		return []byte(`[]`), nil
	}

	var sb strings.Builder
	compact := indent == ""
	sb.WriteString("[")

	for i, item := range array {
		itemBytes, err := marshalValue(item, indent, depth+1)
		if err != nil {
			return []byte(``), err
		}

		if compact {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(string(itemBytes))
		} else {
			sb.WriteString("\n")
			sb.WriteString(strings.Repeat(indent, depth+1))
			sb.WriteString(string(itemBytes))
			sb.WriteString(",")
		}
	}

	if !compact {
		sb.WriteString("\n")
		sb.WriteString(strings.Repeat(indent, depth))
	}
	sb.WriteString("]")
	return []byte(sb.String()), nil
}

// marshalObject handles maps and converts them into JSON5 objects
func marshalObject(obj map[string]any, indent string, depth int) ([]byte, error) {
	if len(obj) == 0 {
		return []byte(`{}`), nil
	}

	var sb strings.Builder
	compact := indent == ""
	sb.WriteString("{")

	keys := make([]string, 0, len(obj))
	for key := range obj {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for i, key := range keys {
		value := obj[key]
		keyStr := marshalKey(key)

		valueBytes, err := marshalValue(value, indent, depth+1)
		if err != nil {
			return []byte(``), err
		}

		if compact {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(keyStr)
			sb.WriteString(": ")
			sb.WriteString(string(valueBytes))
		} else {
			sb.WriteString("\n")
			sb.WriteString(strings.Repeat(indent, depth+1))
			sb.WriteString(keyStr)
			sb.WriteString(": ")
			sb.WriteString(string(valueBytes))
			sb.WriteString(",")
		}
	}

	if !compact {
		sb.WriteString("\n")
		sb.WriteString(strings.Repeat(indent, depth))
	}
	sb.WriteString("}")
	return []byte(sb.String()), nil
}

// marshalKey checks if a key can be unquoted in JSON5 (simple identifier) or must be quoted
func marshalKey(key string) string {
	// Check if the key can be unquoted (simple identifier rules for JSON5)
	if isSimpleIdentifier(key) {
		return key
	}
	// Otherwise, quote the key
	return strconv.Quote(key)
}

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

// isSimpleIdentifier checks if a string qualifies as a simple identifier (unquoted in JSON5)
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
