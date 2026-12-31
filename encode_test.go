package json5

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncode(t *testing.T) {
	testCases := []struct {
		name           string
		v              any
		indent         []string
		assertExpected func(*testing.T, any)
		wantErr        bool
	}{
		{
			name: "Basic",
			v:    map[string]any{"key": "value"},
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, `{key: "value"}`, buf.String())
			},
		},
		{
			name: "Nil",
			v:    nil,
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, "null", buf.String())
			},
		},
		{
			name: "String",
			v:    "hello",
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, `"hello"`, buf.String())
			},
		},
		{
			name: "Bool",
			v:    true,
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, "true", buf.String())
			},
		},
		{
			name: "Array",
			v:    []any{1, "two", false},
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, `[1, "two", false]`, buf.String())
			},
		},
		{
			name: "Unsupported",
			v:    make(chan int),
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name:   "Indent basic",
			v:      map[string]any{"a": 1},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, "{\n  a: 1,\n}", buf.String())
			},
		},
		{
			name:   "Indent with prefix",
			v:      map[string]any{"a": 1},
			indent: []string{">> ", "  "},
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, "{\n>> "+"  a: 1,\n>> }", buf.String())
			},
		},
		{
			name:   "Indent empty",
			v:      map[string]any{},
			indent: []string{"", "  "},
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				assert.Equal(t, "{}", buf.String())
			},
		},
		{
			name:   "Indent no prefix",
			v:      map[string]any{"x": []any{1, 2}},
			indent: []string{"", "\t"},
			assertExpected: func(t *testing.T, v any) {
				buf, ok := v.(bytes.Buffer)
				assert.True(t, ok)
				res := buf.String()
				assert.Contains(t, res, "\n")
				assert.Contains(t, res, "\t")
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			enc := NewEncoder(&buf)
			if len(tc.indent) == 2 {
				enc.SetIndent(tc.indent[0], tc.indent[1])
			}
			err := enc.Encode(tc.v)
			if tc.wantErr {
				assert.Error(t, err, "Succeeded at encoding")
				tc.assertExpected(t, err)
				return
			}
			assert.NoError(t, err, "Failed to encode")
			tc.assertExpected(t, buf)
		})
	}
}
