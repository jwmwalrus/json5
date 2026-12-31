package json5

import "bytes"

// Unmarshal parses JSON5 text and returns the value as a generic any.
// For an encoding/json-compatible API that decodes into a typed Go value, use [Decode].
func Unmarshal(data []byte, v any) error {
	dec := NewDecoder(bytes.NewReader(data))
	return dec.Decode(v)
}

// Valid reports whether data is valid JSON5.
func Valid(data []byte) bool {
	_, err := parseJSON5(data)
	return err == nil
}
