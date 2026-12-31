package json5

import (
	"io"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecode(t *testing.T) {
	testCases := []struct {
		name           string
		r              io.Reader
		v              any
		isPtr          bool
		assertExpected func(*testing.T, any)
		wantErr        bool
	}{
		{
			name: "Any",
			r:    strings.NewReader(`{key: "value", num: 42}`),
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
				assert.Equal(t, 42, m["num"])
			},
		},
		{
			name: "Any null",
			r:    strings.NewReader(`null`),
			v:    "sentinel",
			assertExpected: func(t *testing.T, v any) {
				assert.Nil(t, v)
			},
		},
		{
			name: "Any empty input",
			r:    strings.NewReader(``),
			v:    "sentinel",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err := v.(error)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Map",
			r:    strings.NewReader(`{a: 1, b: "two"}`),
			v:    make(map[string]any),
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, 1, m["a"])
				assert.Equal(t, "two", m["b"])
			},
		},
		{
			name: "Slice",
			r:    strings.NewReader(`[1, "two", true]`),
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{1, "two", true}, s)
			},
		},
		{
			name: "String",
			r:    strings.NewReader(`"hello"`),
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello", s)
			},
		},
		{
			name: "Bool",
			r:    strings.NewReader(`true`),
			assertExpected: func(t *testing.T, v any) {
				b, ok := v.(bool)
				assert.True(t, ok)
				assert.True(t, b)
			},
		},
		{
			name: "Int",
			r:    strings.NewReader(`42`),
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, 42, n)
			},
		},
		{
			name: "Float64",
			r:    strings.NewReader(`3.14`),
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 3.14, f)
			},
		},
		{
			name:  "Promotes to float64",
			r:     strings.NewReader(`42`),
			v:     new(float64),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(*float64)
				assert.True(t, ok)
				assert.Equal(t, 42.0, *f)
			},
		},
		{
			name: "Struct",
			r:    strings.NewReader(`{name: "Alice", age: 30}`),
			v: &struct {
				Name string `json:"name"`
				Age  int    `json:"age"`
			}{},
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				assert.NotNil(t, v)
				p, ok := v.(*struct {
					Name string `json:"name"`
					Age  int    `json:"age"`
				})
				assert.True(t, ok)
				assert.Equal(t, "Alice", p.Name)
				assert.Equal(t, 30, p.Age)
			},
		},
		{
			name: "Struct nested",
			r:    strings.NewReader(`{name: "Bob", address: {city: "NYC"}}`),
			v: &struct {
				Name    string `json:"name"`
				Address struct {
					City string `json:"city"`
				} `json:"address"`
			}{},
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				assert.NotNil(t, v)
				p, ok := v.(*struct {
					Name    string `json:"name"`
					Address struct {
						City string `json:"city"`
					} `json:"address"`
				})
				assert.True(t, ok)
				assert.Equal(t, "Bob", p.Name)
				assert.Equal(t, "NYC", p.Address.City)
			},
		},
		{
			name: "Struct with omitted fields",
			r:    strings.NewReader(`{host: "localhost"}`),
			v: &struct {
				Host string `json:"host"`
				Port int    `json:"port"`
				Name string `json:"name"`
			}{},
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				assert.NotNil(t, v)
				c, ok := v.(*struct {
					Host string `json:"host"`
					Port int    `json:"port"`
					Name string `json:"name"`
				})
				assert.True(t, ok)
				assert.Equal(t, "localhost", c.Host)
				assert.Equal(t, 0, c.Port)
				assert.Equal(t, "", c.Name)
			},
		},
		{
			name: "Struct with array",
			r:    strings.NewReader(`{tags: ["go", "json5"]}`),
			v: &struct {
				Tags []string `json:"tags"`
			}{},
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				assert.NotNil(t, v)
				d, ok := v.(*struct {
					Tags []string `json:"tags"`
				})
				assert.True(t, ok)
				assert.Equal(t, []string{"go", "json5"}, d.Tags)
			},
		},
		{
			name:  "Nil pointer",
			r:     strings.NewReader(`{}`),
			v:     nil,
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err := v.(error)
				assert.Contains(t, err.Error(), "non-nil pointer")
			},
			wantErr: true,
		},
		{
			name:  "Non-pointer",
			r:     strings.NewReader(`{}`),
			v:     make(map[string]any),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err := v.(error)
				assert.Contains(t, err.Error(), "non-nil pointer")
			},
			wantErr: true,
		},
		{
			name:  "Type mismatch",
			r:     strings.NewReader(`42`),
			v:     new(string),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name:  "Bool type mismatch",
			r:     strings.NewReader(`"hello"`),
			v:     new(bool),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name:  "Int type mismatch",
			r:     strings.NewReader(`"hello"`),
			v:     new(int),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name:  "Float64 type mismatch",
			r:     strings.NewReader(`"hello"`),
			v:     new(float64),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Invalid JSON5",
			r:    strings.NewReader(`{key: }`),
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Rejects trailing tokens",
			r:    strings.NewReader(`42 true`),
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "JSON5 features",
			r: strings.NewReader(`{
						// comment
						name: 'Alice',
						hex: 0xFF,
						active: true,
					}`),
			v: make(map[string]any),
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "Alice", m["name"])
				assert.Equal(t, 255, m["hex"])
				assert.Equal(t, true, m["active"])
			},
		},
		{
			name:  "Float64 infinity",
			r:     strings.NewReader(`Infinity`),
			v:     new(float64),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(*float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(1), *f)
			},
		},
		{
			name:  "Float64 neg infinity",
			r:     strings.NewReader(`-Infinity`),
			v:     new(float64),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(*float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(-1), *f)
			},
		},
		{
			name:  "Float64 NaN",
			r:     strings.NewReader(`NaN`),
			v:     new(float64),
			isPtr: true,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(*float64)
				assert.True(t, ok)
				assert.True(t, math.IsNaN(*f))
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dec := NewDecoder(tc.r)
			var err error
			if tc.isPtr {
				err = dec.Decode(tc.v)
			} else {
				err = dec.Decode(&tc.v)
			}
			if tc.wantErr {
				assert.Error(t, err, "Succeeded at decoding")
				tc.assertExpected(t, err)
				return
			}
			assert.NoError(t, err, "Failed to decode")
			tc.assertExpected(t, tc.v)
		})
	}
}

func TestDecodeIntoNonEmptyInterfaceReturnsError(t *testing.T) {
	type named interface{ Name() string }

	dec := NewDecoder(strings.NewReader(`{a: 1}`))
	var v named
	err := dec.Decode(&v)
	assert.Error(t, err)
	assert.Nil(t, v)
}

func TestDecodeMapTypeMismatch(t *testing.T) {
	dec := NewDecoder(strings.NewReader(`[1, 2]`))
	var m map[string]any
	err := dec.Decode(&m)
	assert.Error(t, err)
}

func TestDecodeSliceTypeMismatch(t *testing.T) {
	dec := NewDecoder(strings.NewReader(`{a: 1}`))
	var s []any
	err := dec.Decode(&s)
	assert.Error(t, err)
}
