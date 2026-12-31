package json5

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseJSON5(t *testing.T) {
	testCases := []struct {
		name           string
		data           string
		assertExpected func(*testing.T, any)
		wantErr        bool
	}{
		{
			name: "Object",
			data: `{
				"name": "John Doe",
				"age": 42,
				"married": true,
				"children": null,
				hexadecimal: 0xdecaf,
				"address": {
					"city": "New York",
					"zipcode": 10001
				},
				lineBreaks: "line 1\nline 2
		line 3",
				unicode: "Hello beauty! -\U{0x1F600}-",
				"favorites": ["pizza", 42, false, null, {"item": "book", price: 10.99, "in_stock": true,}]
			}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				expect := map[string]any{
					"address":   map[string]any{"city": "New York", "zipcode": 10001},
					"age":       42,
					"children":  nil,
					"favorites": []any{"pizza", 42, false, nil, map[string]any{"in_stock": true, "item": "book", "price": 10.99}},
					"married":   true,
					"name":      "John Doe", "hexadecimal": 912559, "lineBreaks": "line 1\nline 2\n\t\tline 3",
					"unicode": "Hello beauty! -😀-",
				}
				assert.Equal(t, expect, m)
			},
		},
		{
			name: "Array",
			data: `["a", 'b', 1]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{"a", "b", 1}, a)
			},
		},
		{
			name: "String",
			data: `'a'`,
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "a", s)
			},
		},
		{
			name: "Number",
			data: `42`,
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, 42, n)
			},
		},
		{
			name: "Empty input",
			data: ``,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Whitespace only",
			data: "   \t\n  ",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Comment only, 1",
			data: "// comment only",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Comment only, 2",
			data: "/* comment only */",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Bool true",
			data: "true",
			assertExpected: func(t *testing.T, v any) {
				b, ok := v.(bool)
				assert.True(t, ok)
				assert.Equal(t, true, b)
			},
		},
		{
			name: "Bool false",
			data: "false",
			assertExpected: func(t *testing.T, v any) {
				b, ok := v.(bool)
				assert.True(t, ok)
				assert.Equal(t, false, b)
			},
		},
		{
			name: "Null",
			data: "null",
			assertExpected: func(t *testing.T, v any) {
				assert.Nil(t, v)
			},
		},
		{
			name: "Float",
			data: "3.14",
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 3.14, f)
			},
		},
		{
			name: "Negative number",
			data: "-7",
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, -7, n)
			},
		},
		{
			name: "Negative float",
			data: "-2.5",
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, -2.5, f)
			},
		},
		{
			name: "Hex number",
			data: "0xFF",
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, 255, n)
			},
		},
		{
			name: "Object with line comments",
			data: `{
				// single-line comment
				key: "value",
			}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
			},
		},
		{
			name: "Object with block comments",
			data: `{
				/* multi
 				   line comment */
				key: "value",
			}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
			},
		},
		{
			name: "Object with no comments",
			data: `{key: "value", num: 1}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
				assert.Equal(t, 1, m["num"])
			},
		},
		{
			name: "Empty object",
			data: `{}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Len(t, m, 0)
			},
		},
		{
			name: "Empty array",
			data: `[]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Len(t, a, 0)
			},
		},
		{
			name: "Nested array",
			data: `[[1, 2], [3, 4]]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Len(t, a, 2)
				inner, ok := a[0].([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{1, 2}, inner)
			},
		},
		{
			name: "Object missing colon",
			data: `{key "value"}`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "expected ':'")
			},
			wantErr: true,
		},
		{
			name: "Object bad token",
			data: `{: "value"}`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "expected a string for key")
			},
			wantErr: true,
		},
		{
			name: "Object missing comma or brace",
			data: `{key: "value" other: "val"}`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "expected ',' or '}'")
			},
			wantErr: true,
		},
		{
			name: "Array missing comma or bracket",
			data: `[1 2]`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "expected ',' or ']'")
			},
			wantErr: true,
		},
		{
			name: "Unexpected token",
			data: `@`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Value unexpected token",
			data: `{key: }`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Object with single quote keys",
			data: `{'key': 'value'}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
			},
		},
		{
			name: "Array with mixed types",
			data: `[1, "two", true, null, 3.14, {key: "val"}, [5]]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Len(t, a, 7)
				assert.Equal(t, 1, a[0])
				assert.Equal(t, "two", a[1])
				assert.Equal(t, true, a[2])
				assert.Nil(t, a[3])
				assert.Equal(t, 3.14, a[4])
			},
		},
		{
			name: "Scientific notation",
			data: "1e3",
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 1000.0, f)
			},
		},
		{
			name: "Object trailing comma",
			data: `{a: 1, b: 2,}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, 1, m["a"])
				assert.Equal(t, 2, m["b"])
			},
		},
		{
			name: "Array trailing comma",
			data: `[1, 2, 3,]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{1, 2, 3}, a)
			},
		},
		{
			name: "Positive sign",
			data: `+42`,
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, 42, n)
			},
		},
		{
			name: "Infinity",
			data: `Infinity`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(1), f)
			},
		},
		{
			name: "Negative Infinity",
			data: `-Infinity`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(-1), f)
			},
		},
		{
			name: "Positive Infinity",
			data: `+Infinity`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(1), f)
			},
		},
		{
			name: "NaN",
			data: `NaN`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.True(t, math.IsNaN(f))
			},
		},
		{
			name: "Leading decimal point",
			data: `.5`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 0.5, f)
			},
		},
		{
			name: "Trailing decimal point",
			data: `5.`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 5.0, f)
			},
		},
		{
			name: "Positive float",
			data: `+3.14`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 3.14, f)
			},
		},
		{
			name: "Exponent with sign, 1",
			data: `1e+2`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 100.0, f)
			},
		},
		{
			name: "Exponent with sign, 2",
			data: `1e-2`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 0.01, f)
			},
		},
		{
			name: "Exponent with sign, 3",
			data: `1E+3`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 1000.0, f)
			},
		},
		{
			name: "Signed leading dot, 1",
			data: `+.5`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 0.5, f)
			},
		},
		{
			name: "Signed leading dot, 2",
			data: `-.5`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, -0.5, f)
			},
		},
		{
			name: "Leading dot with exponent",
			data: `.5e2`,
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 50.0, f)
			},
		},
		{
			name: "Negative hex",
			data: `-0xFF`,
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, -255, n)
			},
		},
		{
			name: "Positive hex",
			data: `+0xFF`,
			assertExpected: func(t *testing.T, v any) {
				n, ok := v.(int)
				assert.True(t, ok)
				assert.Equal(t, 255, n)
			},
		},
		{
			name: "Escape backspace",
			data: `"hello\bworld"`,
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello\bworld", s)
			},
		},
		{
			name: "Escape form feed",
			data: `"hello\fworld"`,
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello\fworld", s)
			},
		},
		{
			name: "Escape vertical tab",
			data: `"hello\vworld"`,
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello\vworld", s)
			},
		},
		{
			name: "Escape null char",
			data: `"hello\0world"`,
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello\x00world", s)
			},
		},
		{
			name: "Line continuation",
			data: "\"hello\\\nworld\"",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "helloworld", s)
			},
		},
		{
			name: "Line continuation CRLF",
			data: "\"hello\\\r\nworld\"",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "helloworld", s)
			},
		},
		{
			name: "Object with special numbers",
			data: `{
				inf: Infinity,
				negInf: -Infinity,
				nan: NaN,
				hex: 0xCAFE,
				negHex: -0xBEEF,
				leadingDot: .5,
				trailingDot: 5.,
				pos: +42,
				exp: 1e+5,
			}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, math.Inf(1), m["inf"])
				assert.Equal(t, math.Inf(-1), m["negInf"])
				assert.True(t, math.IsNaN(m["nan"].(float64)))
				assert.Equal(t, 0xCAFE, m["hex"])
				assert.Equal(t, -0xBEEF, m["negHex"])
				assert.Equal(t, 0.5, m["leadingDot"])
				assert.Equal(t, 5.0, m["trailingDot"])
				assert.Equal(t, 42, m["pos"])
				assert.Equal(t, 100000.0, m["exp"])
			},
		},
		{
			name: "Array with special numbers",
			data: `[Infinity, -Infinity, NaN, .5, 5., +3, 1e+2]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Len(t, a, 7)
				assert.Equal(t, math.Inf(1), a[0])
				assert.Equal(t, math.Inf(-1), a[1])
				assert.True(t, math.IsNaN(a[2].(float64)))
				assert.Equal(t, 0.5, a[3])
				assert.Equal(t, 5.0, a[4])
				assert.Equal(t, 3, a[5])
				assert.Equal(t, 100.0, a[6])
			},
		},
		{
			name: "Bare plus",
			data: "+",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Bare minus",
			data: "-",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Null escape followed by digit",
			data: `"\09"`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Line continuation LS",
			data: "\"hello\\\u2028world\"",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "helloworld", s)
			},
		},
		{
			name: "Line continuation PS",
			data: "\"hello\\\u2029world\"",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "helloworld", s)
			},
		},
		{
			name: "Unicode whitespace",
			data: "{a:\u00A01}",
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, 1, m["a"])
			},
		},
		{
			name: "Truncated object",
			data: `{a: 1`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Truncated object after key",
			data: `{a`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Truncated array",
			data: `[1`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Truncated array",
			data: `[1`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Regression: truncated object after colon",
			data: `{a:`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Regression: truncated nested object",
			data: `[{a: 1`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: truncated array in object",
			data: `{a: [1, 2`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: truncated deeply nested",
			data: `{a: {b: {c:`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Regression: array with line comment",
			data: `[
				// comment
				1,
				2,
			]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{1, 2}, a)
			},
		},
		{
			name: "Regression: array with block comment",
			data: `[
				/* multi-line
				   comment */
				1,
				2,
			]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{1, 2}, a)
			},
		},
		{
			name: "Regression: comment between key and colon",
			data: `{key /* comment */ : "value"}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
			},
		},
		{
			name: "Regression: comment between colon and value",
			data: `{key: /* comment */ "value"}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "value", m["key"])
			},
		},
		{
			name: "Regression: comment between array elements",
			data: `[1, /* inline */ 2, 3]`,
			assertExpected: func(t *testing.T, v any) {
				a, ok := v.([]any)
				assert.True(t, ok)
				assert.Equal(t, []any{1, 2, 3}, a)
			},
		},
		{
			name: "Regression: multiple comments only input",
			data: "// comment 1\n/* comment 2 */",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected end of input")
			},
			wantErr: true,
		},
		{
			name: "Regression: unterminated string",
			data: `"unterminated`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: keyword keys",
			data: `{true: 1, false: 2, null: 3, Infinity: 4, NaN: 5}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, map[string]any{
					"true":     1,
					"false":    2,
					"null":     3,
					"Infinity": 4,
					"NaN":      5,
				}, m)
			},
		},
		{
			name: "Regression: En space whitespace",
			data: "{a:\u20021}",
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, 1, m["a"])
			},
		},
		{
			name: "Regression: ideographic space whitespace",
			data: "{a:\u30001}",
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, 1, m["a"])
			},
		},
		{
			name: "Regression: invalid hex number",
			data: `0xZZZZ`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: invalid number",
			data: `123abc`,
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
				err, ok := v.(error)
				assert.True(t, ok)
				assert.Contains(t, err.Error(), "unexpected trailing token")
			},
			wantErr: true,
		},
		{
			name: "Regression: double plus",
			data: "++1",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: double minus",
			data: "--1",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: empty hex",
			data: "0x",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: malformed exponent no digits",
			data: "1e",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: malformed exponent sign only",
			data: "1e+",
			assertExpected: func(t *testing.T, v any) {
				t.Logf("err: %v\n", v)
			},
			wantErr: true,
		},
		{
			name: "Regression: trailing dot with exponent",
			data: "5.e2",
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 500.0, f)
			},
		},
		{
			name: "Regression: signed leading dot with exponent, 1",
			data: "+.5e2",
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, 50.0, f)
			},
		},
		{
			name: "Regression: signed leading dot with exponent, 2",
			data: "-.5e2",
			assertExpected: func(t *testing.T, v any) {
				f, ok := v.(float64)
				assert.True(t, ok)
				assert.Equal(t, -50.0, f)
			},
		},
		{
			name: "Regression: Unicode key object",
			data: `{café: 42}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, 42, m["café"])
			},
		},
		{
			name: "Regression: CJK key object",
			data: `{名前: "太郎"}`,
			assertExpected: func(t *testing.T, v any) {
				m, ok := v.(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "太郎", m["名前"])
			},
		},
		{
			name: "Regression: line continuation CR",
			data: "\"hello\\\rworld\"",
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "helloworld", s)
			},
		},
		{
			name: "Regression: slash escape",
			data: `"hello\/world"`,
			assertExpected: func(t *testing.T, v any) {
				s, ok := v.(string)
				assert.True(t, ok)
				assert.Equal(t, "hello/world", s)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := parseJSON5([]byte(tc.data))
			if tc.wantErr {
				assert.Error(t, err, "Succeeded at parsing JSON5")
				tc.assertExpected(t, err)
				return
			}
			assert.NoError(t, err, "Failed to parse JSON5")
			tc.assertExpected(t, v)
		})
	}
}

func BenchmarkJSON5(b *testing.B) {
	input := []byte(`{
			"name": "John Doe",
			"age": 42,
			"married": true,
			"children": null,
			  hexadecimal: 0xdecaf,
			"address": {
				"city": "New York",
				"zipcode": 10001
			},
			lineBreaks: "line 1\nline 2
			line 3",
			unicode: "Hello beauty! -\U{0x1F600}-",
			"favorites": ["pizza", 42, false, null, {"item": "book", price: 10.99, "in_stock": true,}]
		}`)

	for i := 0; i < b.N; i++ {
		parseJSON5(input)
	}
}

// --- Regression: Deeply nested structures (#18) ---

func TestParseDeeplyNestedObjects(t *testing.T) {
	// Build a deeply nested object: {a: {a: {a: ... "leaf" ...}}}
	depth := 100
	var sb strings.Builder
	for i := 0; i < depth; i++ {
		sb.WriteString(`{a: `)
	}
	sb.WriteString(`"leaf"`)
	for i := 0; i < depth; i++ {
		sb.WriteString(`}`)
	}
	result, err := parseJSON5([]byte(sb.String()))
	assert.NoError(t, err)
	// Walk down to the leaf
	current := result
	for i := 0; i < depth; i++ {
		obj, ok := current.(map[string]any)
		assert.True(t, ok, "level %d should be a map", i)
		current = obj["a"]
	}
	assert.Equal(t, "leaf", current)
}

func TestParseDeeplyNestedArrays(t *testing.T) {
	// Build deeply nested arrays: [[[... 42 ...]]]
	depth := 100
	var sb strings.Builder
	for i := 0; i < depth; i++ {
		sb.WriteString(`[`)
	}
	sb.WriteString(`42`)
	for i := 0; i < depth; i++ {
		sb.WriteString(`]`)
	}
	result, err := parseJSON5([]byte(sb.String()))
	assert.NoError(t, err)
	current := result
	for i := 0; i < depth; i++ {
		arr, ok := current.([]any)
		assert.True(t, ok, "level %d should be an array", i)
		assert.Len(t, arr, 1)
		current = arr[0]
	}
	assert.Equal(t, 42, current)
}
