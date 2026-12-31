package json5

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalHappyPath(t *testing.T) {
	var v any
	err := Unmarshal([]byte(`{"key": "value"}`), &v)
	assert.NoError(t, err)
	obj, ok := v.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "value", obj["key"])
}

func TestUnmarshalRejectsTrailingTokens(t *testing.T) {
	var v any
	err := Unmarshal([]byte(`42 true`), &v)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected trailing token")
}

func TestValidTrue(t *testing.T) {
	cases := []string{
		`{key: "value"}`,
		`[1, 2, 3]`,
		`"hello"`,
		`42`,
		`true`,
		`null`,
		`Infinity`,
		`NaN`,
		`{a: 1, b: 2,}`,    // trailing comma
		`{/* comment */}`,  // comment
		`{'key': 'value'}`, // single quotes
		`{hex: 0xFF}`,      // hex number
	}
	for _, c := range cases {
		assert.True(t, Valid([]byte(c)), "expected valid: %s", c)
	}
}

func TestValidFalse(t *testing.T) {
	cases := []string{
		`{key: }`,
		`[1 2]`,
		`{key "value"}`,
		`42 true`,
	}
	for _, c := range cases {
		assert.False(t, Valid([]byte(c)), "expected invalid: %s", c)
	}
}
