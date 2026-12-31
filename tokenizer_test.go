package json5

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTokenize(t *testing.T) {
	testCases := []struct {
		name   string
		input  string
		tokens []Token
	}{
		{
			name:  "Structural tokens",
			input: `{}[]:,`,
			tokens: []Token{
				{TOKEN_LBRACE, "{"},
				{TOKEN_RBRACE, "}"},
				{TOKEN_LBRACKET, "["},
				{TOKEN_RBRACKET, "]"},
				{TOKEN_COLON, ":"},
				{TOKEN_COMMA, ","},
			},
		},
		{
			name:  "Booleans",
			input: `true false`,
			tokens: []Token{
				{TOKEN_TRUE, "true"},
				{TOKEN_FALSE, "false"},
			},
		},
		{
			name:  "Booleans",
			input: `true false`,
			tokens: []Token{
				{TOKEN_TRUE, "true"},
				{TOKEN_FALSE, "false"},
			},
		},
		{
			name:  "Double quoted string",
			input: `"hello world"`,
			tokens: []Token{
				{TOKEN_STRING, "hello world"},
			},
		},
		{
			name:  "Single quoted string",
			input: `'hello world'`,
			tokens: []Token{
				{TOKEN_STRING, "hello world"},
			},
		},
		{
			name:  "String with escapes",
			input: `"line1\nline2\ttab"`,
			tokens: []Token{
				{TOKEN_STRING, "line1\nline2\ttab"},
			},
		},
		{
			name:  "String with escaped quotes",
			input: `"say \"hi\""`,
			tokens: []Token{
				{TOKEN_STRING, `say "hi"`},
			},
		},
		{
			name:  "Integer number",
			input: `42`,
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
			},
		},
		{
			name:  "Float number",
			input: `3.14`,
			tokens: []Token{
				{TOKEN_NUMBER, "3.14"},
			},
		},
		{
			name:  "Negative number",
			input: `-99`,
			tokens: []Token{
				{TOKEN_NUMBER, "-99"},
			},
		},
		{
			name:  "Hex number",
			input: `0xFF`,
			tokens: []Token{
				{TOKEN_NUMBER, "0xFF"},
			},
		},
		{
			name:  "Scientific notation",
			input: `1e10`,
			tokens: []Token{
				{TOKEN_NUMBER, "1e10"},
			},
		},
		{
			name:  "Unquoted identifier",
			input: `myKey`,
			tokens: []Token{
				{TOKEN_STRING, "myKey"},
			},
		},
		{
			name:  "Identifier with dollar and underscore",
			input: `$_key123`,
			tokens: []Token{
				{TOKEN_STRING, "$_key123"},
			},
		},
		{
			name:  "Line comment",
			input: "// this is a comment\nkey",
			tokens: []Token{
				{TOKEN_COMMENT, "// this is a comment"},
				{TOKEN_STRING, "key"},
			},
		},
		{
			name:  "block comment",
			input: "/* multi\nline */key",
			tokens: []Token{
				{TOKEN_COMMENT, "/* multi\nline */"},
				{TOKEN_STRING, "key"},
			},
		},
		{
			name:  "Unknown character",
			input: `@`,
			tokens: []Token{
				{TOKEN_UNKNOWN, "@"},
			},
		},
		{
			name:   "Whitespace",
			input:  "  \t\n\r  ",
			tokens: []Token{},
		},
		{
			name:  "Complete object",
			input: `{key: "value", num: 42}`,
			tokens: []Token{
				{TOKEN_LBRACE, "{"},
				{TOKEN_STRING, "key"},
				{TOKEN_COLON, ":"},
				{TOKEN_STRING, "value"},
				{TOKEN_COMMA, ","},
				{TOKEN_STRING, "num"},
				{TOKEN_COLON, ":"},
				{TOKEN_NUMBER, "42"},
				{TOKEN_RBRACE, "}"},
			},
		},
		{
			name:  "Unicode whitespace",
			input: "42\u00A0true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "LS whitespace",
			input: "42\u2028true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "PS whitespace",
			input: "42\u2029true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "BOM whitespace",
			input: "\uFEFF42",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
			},
		},
		{
			name:  "Bare plus",
			input: "+",
			tokens: []Token{
				{TOKEN_UNKNOWN, "+"},
			},
		},
		{
			name:  "Bare minus",
			input: "-",
			tokens: []Token{
				{TOKEN_UNKNOWN, "-"},
			},
		},
		{
			name:  "Plus followed by non-number",
			input: "+abc",
			tokens: []Token{
				{TOKEN_UNKNOWN, "+"},
				{TOKEN_STRING, "abc"},
			},
		},
		{
			name:  "Multi-byte string contents",
			input: `"hello 🌍 world"`,
			tokens: []Token{
				{TOKEN_STRING, "hello 🌍 world"},
			},
		},
		{
			name:  "Unterminated block comment",
			input: "/* unterminated comment",
			tokens: []Token{
				{TOKEN_COMMENT, "/* unterminated comment"},
			},
		},
		{
			name:  "Regression: En space",
			input: "42\u2002true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: Em space",
			input: "42\u2003true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: Thin space",
			input: "42\u2009true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: ideographic space",
			input: "42\u3000true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: Ogham space mark",
			input: "42\u1680true",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: narrow no-break space",
			input: "42\u202Ftrue",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: medium mathematical space",
			input: "42\u205Ftrue",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: unterminated double-quoted string",
			input: `"unterminated`,
			tokens: []Token{
				{TOKEN_UNKNOWN, "unterminated string"},
			},
		},
		{
			name:  "Regression: unterminated single-quoted string",
			input: `'unterminated`,
			tokens: []Token{
				{TOKEN_UNKNOWN, "unterminated string"},
			},
		},
		{
			name:  "Regression: block comment with multi-byte chars",
			input: "/* hello 🌍 world */42",
			tokens: []Token{
				{TOKEN_COMMENT, "/* hello 🌍 world */"},
				{TOKEN_NUMBER, "42"},
			},
		},
		{
			name:  "Regression: block comment with CJK",
			input: "/* 日本語テスト */true",
			tokens: []Token{
				{TOKEN_COMMENT, "/* 日本語テスト */"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: unterminated comment minimal",
			input: "/*",
			tokens: []Token{
				{TOKEN_COMMENT, "/*"},
			},
		},
		{
			name:  "Regression: unterminated comment with star",
			input: "/* almost *",
			tokens: []Token{
				{TOKEN_COMMENT, "/* almost *"},
			},
		},
		{
			name:  "Regression: invalid escape produces unknown",
			input: `"\09"`,
			tokens: []Token{
				{TOKEN_UNKNOWN, "invalid escape sequence: \\0 followed by digit"},
			},
		},
		{
			name:  "Regression: line comment at eof",
			input: "42 // comment at eof",
			tokens: []Token{
				{TOKEN_NUMBER, "42"},
				{TOKEN_COMMENT, "// comment at eof"},
			},
		},
		{
			name:  "Regression: line comment terminated by LS",
			input: "// comment\u2028true",
			tokens: []Token{
				{TOKEN_COMMENT, "// comment"},
				{TOKEN_TRUE, "true"},
			},
		},
		{
			name:  "Regression: line comment terminated by PS",
			input: "// comment\u2029false",
			tokens: []Token{
				{TOKEN_COMMENT, "// comment"},
				{TOKEN_FALSE, "false"},
			},
		},
		{
			name:  "Regression: double plus",
			input: "++1",
			tokens: []Token{
				{TOKEN_UNKNOWN, "+"},
				{TOKEN_NUMBER, "+1"},
			},
		},
		{
			name:  "Regression: double minus",
			input: "--1",
			tokens: []Token{
				{TOKEN_UNKNOWN, "-"},
				{TOKEN_NUMBER, "-1"},
			},
		},
		{
			name:  "Regression: empty hex",
			input: "0x",
			tokens: []Token{
				{TOKEN_NUMBER, "0x"},
			},
		},
		{
			name:  "Regression: malformed exponent no digits",
			input: "1e",
			tokens: []Token{
				{TOKEN_NUMBER, "1e"},
			},
		},
		{
			name:  "Regression: malformed exponent sign no digits",
			input: "1e+",
			tokens: []Token{
				{TOKEN_NUMBER, "1e+"},
			},
		},
		{
			name:  "Regression: malformed exponent uppercase",
			input: "1E-",
			tokens: []Token{
				{TOKEN_NUMBER, "1E-"},
			},
		},
		{
			name:  "Regression: trailing dot with exponent",
			input: "5.e2",
			tokens: []Token{
				{TOKEN_NUMBER, "5.e2"},
			},
		},
		{
			name:  "Regression: signed leading dot with exponent, 1",
			input: "+.5e2",
			tokens: []Token{
				{TOKEN_NUMBER, "+.5e2"},
			},
		},
		{
			name:  "Regression: signed leading dot with exponent, 2",
			input: "-.5e2",
			tokens: []Token{
				{TOKEN_NUMBER, "-.5e2"},
			},
		},
		{
			name:  "Regression: unicode identifier",
			input: "café",
			tokens: []Token{
				{TOKEN_STRING, "café"},
			},
		},
		{
			name:  "Regression: unicode identifier CJK",
			input: "名前",
			tokens: []Token{
				{TOKEN_STRING, "名前"},
			},
		},
		{
			name:  "Regression: minus dot",
			input: "-.",
			tokens: []Token{
				{TOKEN_NUMBER, "-."},
			},
		},
		{
			name:  "Regression: exponent variation, 1",
			input: "1e0",
			tokens: []Token{
				{TOKEN_NUMBER, "1e0"},
			},
		},
		{
			name:  "Regression: exponent variation, 2",
			input: "1E1",
			tokens: []Token{
				{TOKEN_NUMBER, "1E1"},
			},
		},
		{
			name:  "Regression: exponent variation, 3",
			input: "1e+0",
			tokens: []Token{
				{TOKEN_NUMBER, "1e+0"},
			},
		},
		{
			name:  "Regression: exponent variation, 4",
			input: "1e-0",
			tokens: []Token{
				{TOKEN_NUMBER, "1e-0"},
			},
		},
		{
			name:  "Regression: exponent variation, 5",
			input: "1e10",
			tokens: []Token{
				{TOKEN_NUMBER, "1e10"},
			},
		},
		{
			name:  "Regression: exponent variation, 6",
			input: "1E+10",
			tokens: []Token{
				{TOKEN_NUMBER, "1E+10"},
			},
		},
		{
			name:  "Regression: exponent variation, 7",
			input: "1e-3",
			tokens: []Token{
				{TOKEN_NUMBER, "1e-3"},
			},
		},
		{
			name:  "Regression: exponent variation, 8",
			input: "2.5e4",
			tokens: []Token{
				{TOKEN_NUMBER, "2.5e4"},
			},
		},
		{
			name:  "Regression: exponent variation, 9",
			input: "0.1e-2",
			tokens: []Token{
				{TOKEN_NUMBER, "0.1e-2"},
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokens := Tokenize(tc.input)
			assert.Len(t, tokens, len(tc.tokens))
			for i := range tokens {
				assert.Equal(t, tc.tokens[i].Type, tokens[i].Type)
				assert.Equal(t, tc.tokens[i].Value, tokens[i].Value)
			}
		})
	}
}

func TestProcessEscapeSequences(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		expect  string
		wantErr bool
	}{
		{
			name:   "New line",
			input:  `hello\nworld`,
			expect: "hello\nworld",
		},
		{
			name:   "Carriage return",
			input:  `hello\rworld`,
			expect: "hello\rworld",
		},
		{
			name:   "Tab",
			input:  `hello\tworld`,
			expect: "hello\tworld",
		},
		{
			name:   "Backslash",
			input:  `hello\\world`,
			expect: `hello\world`,
		},
		{
			name:   "Double quote",
			input:  `say \"hi\"`,
			expect: `say "hi"`,
		},
		{
			name:   "Single quote",
			input:  `it\'s`,
			expect: "it's",
		},
		{
			name:   "Unicode4",
			input:  `\u0041`,
			expect: "A",
		},
		{
			name:   "Unicode8",
			input:  `\U0001F600`,
			expect: "\U0001F600",
		},
		{
			name:   "Unicode braces",
			input:  `\u{41}`,
			expect: "A",
		},
		{
			name:   "Unicode braces with prefix",
			input:  `\u{0x1F600}`,
			expect: "\U0001F600",
		},
		{
			name:   "Unicode braces upper U",
			input:  `\U{41}`,
			expect: "A",
		},
		{
			name:    "Invalid unicode braces",
			input:   `\u{41`,
			expect:  "incomplete",
			wantErr: true,
		},
		{
			name:    "Invalid unicode hex",
			input:   `\uZZZZ`,
			wantErr: true,
		},
		{
			name:    "Invalid unicode8 hex",
			input:   `\UZZZZZZZZ`,
			wantErr: true,
		},
		{
			name:    "Invalid unicode short",
			input:   `\u41`,
			wantErr: true,
		},
		{
			name:    "invalid upper U short",
			input:   `\U41`,
			wantErr: true,
		},
		{
			name:   "Unknown sequence",
			input:  `\z`,
			expect: `\z`,
		},
		{
			name:   "No escape",
			input:  `hello`,
			expect: "hello",
		},
		{
			name:    "Invalid braces hex",
			input:   `\u{ZZZZ}`,
			wantErr: true,
		},
		{
			name:    "Null followed by digit",
			input:   `\09`,
			expect:  "\\0 followed by digit",
			wantErr: true,
		},
		{
			name:   "Null alone",
			input:  `\0`,
			expect: "\x00",
		},
		{
			name:   "Null followed by non-digit",
			input:  `\0a`,
			expect: "\x00a",
		},
		{
			name:   "Line continuation LS",
			input:  "hello\\\u2028world",
			expect: "helloworld",
		},
		{
			name:   "Line continuation PS",
			input:  "hello\\\u2029world",
			expect: "helloworld",
		},
		{
			name:   "Slash",
			input:  `\/`,
			expect: "/",
		},
		{
			name:   "Regression: unknown must write both chars",
			input:  `abc\zdef`,
			expect: "abc\\zdef",
		},
		{
			name:   "Regression: multiple unknowns",
			input:  `\x\y\z`,
			expect: "\\x\\y\\z",
		},
		{
			name:   "Regression: line continuation CR",
			input:  "hello\\\rworld",
			expect: "helloworld",
		},
		{
			name:   "Regression: line continuation CRLF",
			input:  "hello\\\r\nworld",
			expect: "helloworld",
		},
		{
			name:   "Regression: line continuation LF",
			input:  "hello\\\nworld",
			expect: "helloworld",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := processEscapeSequences(tc.input)
			if tc.wantErr {
				t.Logf("err: %v\n", err)
				assert.Error(t, err, "Succeeded at processing escape sequence")
				if len(tc.expect) > 0 {
					assert.Contains(t, err.Error(), tc.expect, "Error does not contain expected")
				}
				return
			}
			assert.NoError(t, err, "Failed to process escape sequence")
			assert.Equal(t, tc.expect, output, "Output does not match expected")
		})
	}
}

// Helper function tests

func TestIsWhitespace(t *testing.T) {
	assert.True(t, isWhitespace(' '))
	assert.True(t, isWhitespace('\t'))
	assert.True(t, isWhitespace('\n'))
	assert.True(t, isWhitespace('\r'))
	assert.False(t, isWhitespace('a'))
	assert.False(t, isWhitespace('0'))
}

func TestIsDigit(t *testing.T) {
	assert.True(t, isDigit('0'))
	assert.True(t, isDigit('9'))
	assert.False(t, isDigit('a'))
	assert.False(t, isDigit(' '))
}

func TestIsHexDigit(t *testing.T) {
	assert.True(t, isHexDigit('0'))
	assert.True(t, isHexDigit('9'))
	assert.True(t, isHexDigit('a'))
	assert.True(t, isHexDigit('f'))
	assert.True(t, isHexDigit('A'))
	assert.True(t, isHexDigit('F'))
	assert.False(t, isHexDigit('g'))
	assert.False(t, isHexDigit('z'))
}

func TestIsIdentifierStart(t *testing.T) {
	assert.True(t, isIdentifierStart('a'))
	assert.True(t, isIdentifierStart('Z'))
	assert.True(t, isIdentifierStart('_'))
	assert.True(t, isIdentifierStart('$'))
	assert.False(t, isIdentifierStart('0'))
	assert.False(t, isIdentifierStart('-'))
}

func TestIsIdentifierPart(t *testing.T) {
	assert.True(t, isIdentifierPart('a'))
	assert.True(t, isIdentifierPart('Z'))
	assert.True(t, isIdentifierPart('_'))
	assert.True(t, isIdentifierPart('$'))
	assert.True(t, isIdentifierPart('5'))
	assert.False(t, isIdentifierPart('-'))
	assert.False(t, isIdentifierPart(' '))
}

func TestIsLineTerminator(t *testing.T) {
	assert.True(t, isLineTerminator('\n'))
	assert.True(t, isLineTerminator('\r'))
	assert.True(t, isLineTerminator('\u2028'))
	assert.True(t, isLineTerminator('\u2029'))
	assert.False(t, isLineTerminator(' '))
	assert.False(t, isLineTerminator('a'))
}

func TestTokenTypeString(t *testing.T) {
	assert.Equal(t, "LBRACE", TOKEN_LBRACE.String())
	assert.Equal(t, "STRING", TOKEN_STRING.String())
	assert.Equal(t, "NUMBER", TOKEN_NUMBER.String())
	assert.Equal(t, "COMMENT", TOKEN_COMMENT.String())
	assert.Equal(t, "UNKNOWN", TOKEN_UNKNOWN.String())
	assert.Equal(t, "TRUE", TOKEN_TRUE.String())
	assert.Equal(t, "FALSE", TOKEN_FALSE.String())
	assert.Equal(t, "NULL", TOKEN_NULL.String())
	assert.Equal(t, "RBRACE", TOKEN_RBRACE.String())
	assert.Equal(t, "LBRACKET", TOKEN_LBRACKET.String())
	assert.Equal(t, "RBRACKET", TOKEN_RBRACKET.String())
	assert.Equal(t, "COLON", TOKEN_COLON.String())
	assert.Equal(t, "COMMA", TOKEN_COMMA.String())
	assert.Contains(t, TokenType(99).String(), "TokenType(99)")
}
