package json5

import "io"

// An Encoder writes JSON values to an output stream.
type Encoder struct {
	w   io.Writer
	err error

	prefix string
	indent string
}

// NewEncoder returns a new encoder that writes to w.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w}
}

// Encode returns the JSON5 encoding of v as []byte.
// Its signature mirrors encoding/json.Marshal.
//
// Encode currently supports the same value types as [Marshal]:
// nil, bool, numeric types, string, []any, and map[string]any.
func (enc *Encoder) Encode(v any) error {
	if enc.err != nil {
		return enc.err
	}

	bv, err := marshalValue(v, enc.indent, 0)
	if err != nil {
		return err
	}

	_, err = enc.w.Write(applyPrefix(bv, enc.prefix))
	if err != nil {
		enc.err = err
	}
	return err
}

// SetIndent instructs the encoder to format each subsequent encoded
// value as if indented by the package-level function Indent(dst, src, prefix, indent).
// Calling SetIndent("", "") disables indentation.
func (enc *Encoder) SetIndent(prefix, indent string) {
	enc.prefix = prefix
	enc.indent = indent
}
