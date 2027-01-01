package json5

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarshal(t *testing.T) {
	testCases := []struct {
		name           string
		v              any
		indent         []string
		assertExpected func(*testing.T, any)
		wantErr        bool
	}{
		{
			name: "Nil",
			v:    nil,
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "null", string(bv))
			},
		},
		{
			name: "True",
			v:    true,
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "true", string(bv))
			},
		},
		{
			name: "False",
			v:    false,
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "false", string(bv))
			},
		},
		{
			name: "Int8",
			v:    int8(8),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "8", string(bv))
			},
		},
		{
			name: "Int16",
			v:    int16(16),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "16", string(bv))
			},
		},
		{
			name: "Int32",
			v:    int32(32),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "32", string(bv))
			},
		},
		{
			name: "Int64",
			v:    int64(64),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "64", string(bv))
			},
		},
		{
			name: "Uint8",
			v:    uint8(8),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "8", string(bv))
			},
		},
		{
			name: "Uint16",
			v:    uint16(16),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "16", string(bv))
			},
		},
		{
			name: "Uint32",
			v:    uint32(32),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "32", string(bv))
			},
		},
		{
			name: "Uint64",
			v:    uint64(64),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "64", string(bv))
			},
		},
		{
			name: "Int",
			v:    int(42),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "42", string(bv))
			},
		},
		{
			name: "Uint",
			v:    uint(1),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "1", string(bv))
			},
		},
		{
			name: "Float32",
			v:    float32(1.5),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "1.5", string(bv))
			},
		},
		{
			name: "Float64",
			v:    float64(3.14),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "3.14", string(bv))
			},
		},
		{
			name: "String",
			v:    "Hello\nWorld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "\"Hello\\nWorld\"", string(bv))
			},
		},
		{
			name: "String escaping, backslash",
			v:    `back\slash`,
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"back\\slash"`, string(bv))
			},
		},
		{
			name: "String escaping, double quote",
			v:    `say "hi"`,
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"say \"hi\""`, string(bv))
			},
		},
		{
			name: "String escaping, carriage return",
			v:    "hello\rworld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\rworld"`, string(bv))
			},
		},
		{
			name: "String escaping, tab",
			v:    "hello\tworld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\tworld"`, string(bv))
			},
		},
		{
			name: "String escaping, newline",
			v:    "hello\nworld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\nworld"`, string(bv))
			},
		},
		{
			name: "String escaping, combined",
			v:    "a\tb\nc\\d\"e\r",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"a\tb\nc\\d\"e\r"`, string(bv))
			},
		},
		{
			name: "String escaping, backspace",
			v:    "hello\bworld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\bworld"`, string(bv))
			},
		},
		{
			name: "String escaping, form feed",
			v:    "hello\fworld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\fworld"`, string(bv))
			},
		},
		{
			name: "String escaping, vertical tab",
			v:    "hello\vworld",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\vworld"`, string(bv))
			},
		},
		{
			name: "String escaping, null byte",
			v:    "hello\x00world",
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `"hello\0world"`, string(bv))
			},
		},
		{
			name: "Unsupported type",
			v:    make(chan int),
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unsupported type")
			},
			wantErr: true,
		},
		{
			name: "Array",
			v:    []any{"a", 1, true, nil},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `["a", 1, true, null]`, string(bv))
			},
		},
		{
			name: "Array empty",
			v:    []any{},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `[]`, string(bv))
			},
		},
		{
			name: "Array nested error",
			v:    []any{"ok", make(chan int)},
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unsupported type")
			},
			wantErr: true,
		},
		{
			name: "Map",
			v: map[string]any{
				"name": "John Doe",
				"age":  42,
				"address": map[string]any{
					"city":    "New York",
					"zipcode": 10001,
				},
			},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{address: {city: "New York", zipcode: 10001}, age: 42, name: "John Doe"}`, string(bv))
			},
		},
		{
			name: "Empty map",
			v:    map[string]any{},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{}`, string(bv))
			},
		},
		{
			name: "Nested map error",
			v:    map[string]any{"bad": make(chan int)},
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unsupported type")
			},
			wantErr: true,
		},
		{
			name: "Complex map",
			v: map[string]any{
				"simpleKey": "value",
				"complex key": map[string]any{
					"nestedKey": "nestedValue",
				},
			},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{"complex key": {nestedKey: "nestedValue"}, simpleKey: "value"}`, string(bv))
			},
		},
		{
			name: "Indent map",
			v: map[string]any{
				"name": "Alice",
				"pets": []any{"cat", "dog"},
			},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{\n  name: \"Alice\",\n  pets: [\n    \"cat\",\n    \"dog\",\n  ],\n}", string(bv))
			},
		},
		{
			name: "Indent nested map",
			v: map[string]any{
				"outer": map[string]any{
					"inner": "value",
				},
			},
			indent: []string{"", "\t"},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{\n\touter: {\n\t\tinner: \"value\",\n\t},\n}", string(bv))
			},
		},
		{
			name: "Struct",
			v: struct {
				Name    string `json:"name"`
				Age     int    `json:"age"`
				Address struct {
					City    string `json:"city"`
					ZipCode int    `json:"zipcode"`
				} `json:"address"`
			}{
				Name: "John Doe",
				Age:  42,
				Address: struct {
					City    string `json:"city"`
					ZipCode int    `json:"zipcode"`
				}{
					City:    "New York",
					ZipCode: 10001,
				},
			},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{name: "John Doe", age: 42, address: {city: "New York", zipcode: 10001}}`, string(bv))
			},
		},
		{
			name: "Empty struct",
			v:    struct{}{},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{}`, string(bv))
			},
		},
		{
			name: "Nested struct error",
			v: struct {
				Bad chan int `json:"bad"`
			}{Bad: make(chan int)},
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unsupported type")
			},
			wantErr: true,
		},
		{
			name: "Complex struct",
			v: struct {
				SimpleKey  string `json:"simpleKey"`
				ComplexKey struct {
					NestedKey string `json:"nestedKey"`
				} `json:"complex key"`
			}{
				SimpleKey: "value",
				ComplexKey: struct {
					NestedKey string `json:"nestedKey"`
				}{
					NestedKey: "nestedValue",
				},
			},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{simpleKey: "value", "complex key": {nestedKey: "nestedValue"}}`, string(bv))
			},
		},
		{
			name: "Indent struct",
			v: struct {
				Name string   `json:"name"`
				Pets []string `json:"pets"`
			}{
				Name: "Alice",
				Pets: []string{"cat", "dog"},
			},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{\n  name: \"Alice\",\n  pets: [\n    \"cat\",\n    \"dog\",\n  ],\n}", string(bv))
			},
		},
		{
			name: "Indent nested struct",
			v: struct {
				Outer struct {
					Inner string `json:"inner"`
				} `json:"outer"`
			}{
				Outer: struct {
					Inner string `json:"inner"`
				}{Inner: "value"},
			},
			indent: []string{"", "\t"},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{\n\touter: {\n\t\tinner: \"value\",\n\t},\n}", string(bv))
			},
		},
		{
			name:   "Indent array trailing commas",
			v:      []string{"a", "b"},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "[\n  \"a\",\n  \"b\",\n]", string(bv))
			},
		},
		{
			name:   "Indent map trailing commas",
			v:      map[string]any{"z": 1},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{\n  z: 1,\n}", string(bv))
			},
		},
		{
			name: "Indent struct trailing commas",
			v: struct {
				Z int `json:"z"`
			}{Z: 1},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{\n  z: 1,\n}", string(bv))
			},
		},
		{
			name: "Compact array no trailing comma",
			v:    []int{1, 2},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "[1, 2]", string(bv))
			},
		},
		{
			name: "Compact map no trailing comma",
			v:    map[string]any{"a": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{a: 1}", string(bv))
			},
		},
		{
			name: "Compact struct no trailing comma",
			v: struct {
				A int `json:"a"`
			}{A: 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "{a: 1}", string(bv))
			},
		},
		{
			name: "Map value type",
			v:    map[string]int{"a": 1, "b": 2, "c": 3},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{a: 1, b: 2, c: 3}`, string(bv))
			},
		},
		{
			name: "Pointer struct",
			v: &struct {
				Name    string `json:"name"`
				Age     int    `json:"age"`
				City    string `json:"city"`
				Country string `json:"country"`
			}{Name: "Alice", Age: 30, City: "New York", Country: "USA"},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{name: "Alice", age: 30, city: "New York", country: "USA"}`, string(bv))
			},
		},
		{
			name: "Untagged struct",
			v: &struct {
				Name    string
				Age     int
				City    string
				Country string
			}{Name: "Alice", Age: 30, City: "New York", Country: "USA"},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, `{Name: "Alice", Age: 30, City: "New York", Country: "USA"}`, string(bv))
			},
		},

		{
			name: "Key identifiers, dollar sign key",
			v:    map[string]any{"$key": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Contains(t, string(bv), "$key: 1")
			},
		},
		{
			name: "Key identifiers, underscore key",
			v:    map[string]any{"_key": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Contains(t, string(bv), "_key: 1")
			},
		},
		{
			name: "Key identifiers, alphanumeric key",
			v:    map[string]any{"key1": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Contains(t, string(bv), "key1: 1")
			},
		},
		{
			name: "Key identifiers, empty key",
			v:    map[string]any{"": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Contains(t, string(bv), `"": 1`)
			},
		},
		{
			name: "Key identifiers, key with space",
			v:    map[string]any{"a b": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Contains(t, string(bv), `"a b": 1`)
			},
		},
		{
			name: "Key identifiers, key starts with digit",
			v:    map[string]any{"1key": 1},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Contains(t, string(bv), `"1key": 1`)
			},
		},
		{
			name: "Infinity",
			v:    math.Inf(1),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "Infinity", string(bv))
			},
		},
		{
			name: "Negative Infinity",
			v:    math.Inf(-1),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "-Infinity", string(bv))
			},
		},
		{
			name: "NaN",
			v:    math.NaN(),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "NaN", string(bv))
			},
		},
		{
			name: "Float32 Infinity",
			v:    float32(math.Inf(1)),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "Infinity", string(bv))
			},
		},
		{
			name: "Float32 Negative Infinity",
			v:    float32(math.Inf(-1)),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "-Infinity", string(bv))
			},
		},
		{
			name: "Float32 NaN",
			v:    float32(math.NaN()),
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.Equal(t, "NaN", string(bv))
			},
		},
		{
			name: "Regression: compact map",
			v:    map[string]any{"a": 1, "b": 2},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				assert.NotContains(t, string(bv), "\n", "Compact output should have no newlines")
			},
		},
		{
			name:   "Regression: indent map",
			v:      map[string]any{"a": 1, "b": 2},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				res := string(bv)
				assert.Contains(t, res, "\n", "Indented output should have newlines")
				assert.Contains(t, res, "  ", "Indented output should have indent")
			},
		},
		{
			name: "Regression: compact array",
			v:    []int{1, 2, 3},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				res := string(bv)
				assert.NotContains(t, res, "\n", "compact output should have no newlines")
				assert.Equal(t, "[1, 2, 3]", res)
			},
		},
		{
			name:   "Regression: indent array",
			v:      []int{1, 2, 3},
			indent: []string{"", "\t"},
			assertExpected: func(t *testing.T, v any) {
				bv, ok := v.([]byte)
				assert.True(t, ok)
				res := string(bv)
				assert.Contains(t, res, "\n")
				assert.Contains(t, res, "\t")
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var bv []byte
			var err error
			if len(tc.indent) == 2 {
				bv, err = MarshalIndent(tc.v, tc.indent[0], tc.indent[1])
			} else {
				bv, err = Marshal(tc.v)
			}
			if tc.wantErr {
				assert.Error(t, err, "Succeeded at marshaling value")
				tc.assertExpected(t, err)
				return
			}
			assert.NoError(t, err, "Failed to marshal value")
			tc.assertExpected(t, bv)
		})
	}
}
