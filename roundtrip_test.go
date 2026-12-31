package json5

import (
	"bytes"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoundTripEncodeDecodeMap(t *testing.T) {
	original := map[string]any{"name": "Alice", "age": 30}
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	err := enc.Encode(original)
	assert.NoError(t, err)

	var decoded map[string]any
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	err = dec.Decode(&decoded)
	assert.NoError(t, err)
	assert.Equal(t, "Alice", decoded["name"])
	assert.Equal(t, 30, decoded["age"])
}

func TestRoundTripEncodeDecodeSlice(t *testing.T) {
	original := []any{"a", 1, true, nil}
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	err := enc.Encode(original)
	assert.NoError(t, err)

	var decoded []any
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	err = dec.Decode(&decoded)
	assert.NoError(t, err)
	assert.Equal(t, "a", decoded[0])
	assert.Equal(t, 1, decoded[1])
	assert.Equal(t, true, decoded[2])
	assert.Nil(t, decoded[3])
}

func TestRoundTripEncodeDecodeStruct(t *testing.T) {
	type Item struct {
		Name  string `json:"name"`
		Price int    `json:"price"`
	}
	original := map[string]any{"name": "Widget", "price": 10}
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	err := enc.Encode(original)
	assert.NoError(t, err)

	var item Item
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	err = dec.Decode(&item)
	assert.NoError(t, err)
	assert.Equal(t, "Widget", item.Name)
	assert.Equal(t, 10, item.Price)
}

func TestRoundTripEncodeDecodeScalar(t *testing.T) {
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	err := enc.Encode("hello world")
	assert.NoError(t, err)

	var s string
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	err = dec.Decode(&s)
	assert.NoError(t, err)
	assert.Equal(t, "hello world", s)
}

func TestRoundTripMarshalUnmarshal(t *testing.T) {
	testCases := []struct {
		name           string
		v              any
		indent         []string
		assertExpected func(*testing.T, any)
	}{
		{
			name: "Infinity",
			v:    math.Inf(1),
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(1), f)
			},
		},
		{
			name: "Negative Infinity",
			v:    math.Inf(-1),
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(-1), f)
			},
		},
		{
			name: "NaN",
			v:    math.NaN(),
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.True(t, math.IsNaN(f))
			},
		},
		{
			name: "Backspace",
			v:    "a\bb",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "a\bb", s)
			},
		},
		{
			name: "Form Feed",
			v:    "a\fb",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "a\fb", s)
			},
		},
		{
			name: "Vertical Tab",
			v:    "a\vb",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "a\vb", s)
			},
		},
		{
			name: "Null Byte",
			v:    "a\x00b",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "a\x00b", s)
			},
		},
		{
			name: "Regression: complex object",
			v: map[string]any{
				"name":   "Alice",
				"age":    30,
				"active": true,
				"score":  3.14,
				"data":   nil,
				"tags":   []any{"go", "json5"},
				"nested": map[string]any{
					"inner": "value",
				},
			},
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				expect := map[string]any{
					"name":   "Alice",
					"age":    30,
					"active": true,
					"score":  3.14,
					"data":   nil,
					"tags":   []any{"go", "json5"},
					"nested": map[string]any{
						"inner": "value",
					},
				}
				assert.Equal(t, expect, m)
			},
		},
		{
			name: "Regression: indent complex object",
			v: map[string]any{
				"items": []any{1, "two", true, nil},
				"meta":  map[string]any{"version": 2},
			},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				expect := map[string]any{
					"items": []any{1, "two", true, nil},
					"meta":  map[string]any{"version": 2},
				}
				assert.Equal(t, expect, m)
			},
		},
		{
			name:   "Regression: string with slash",
			v:      "hello/world",
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello/world", s)
			},
		},
		{
			name:   "Regression: string with all control chars combined",
			v:      "\b\f\v\x00\t\n\r",
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "\b\f\v\x00\t\n\r", s)
			},
		},
		{
			name:   "Regression: multi-byte strings",
			v:      "hello 🌍 café 日本語",
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello 🌍 café 日本語", s)
			},
		},
		{
			name:   "Regression: special numbers in containers",
			v:      []any{math.Inf(1), math.Inf(-1), math.NaN()},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(1), a[0])
				assert.Equal(t, math.Inf(-1), a[1])
				assert.True(t, math.IsNaN(a[2].(float64)))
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
			assert.NoError(t, err, "Failed to marshal value")
			var res any
			err = Unmarshal(bv, &res)
			assert.NoError(t, err, "Failed to unmarshal value")
			tc.assertExpected(t, res)
		})
	}
}

func TestRoundTripObjectWithComments(t *testing.T) {
	input := []byte(`{
		// name field
		name: "Alice",
		/* age */
		age: 30,
	}`)
	var parsed any
	err := Unmarshal(input, &parsed)
	assert.NoError(t, err)
	marshaled, err := Marshal(parsed)
	assert.NoError(t, err)
	var reparsed any
	err = Unmarshal(marshaled, &reparsed)
	assert.NoError(t, err)
	assert.Equal(t, parsed, reparsed)
}
