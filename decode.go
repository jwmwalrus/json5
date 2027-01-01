package json5

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
)

// A Decoder reads and decodes JSON5 values from an input stream.
type Decoder struct {
	r   io.Reader
	buf []byte
	err error
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r}
}

// Decode parses JSON5 data and stores the result in the value pointed to by v.
// Its signature mirrors encoding/json.Unmarshal: it accepts []byte input and
// decodes into a caller-supplied pointer.
//
// If v is nil or not a pointer, Decode returns an error.
//
// Supported target types:
//   - *any, *map[string]any, *[]any — populated directly from the parsed tree
//   - *string, *bool, *int, *float64 — populated when the JSON5 value is a matching scalar
//   - *struct — decoded via encoding/json round-trip (JSON5 → generic tree → JSON → struct)
//
// For struct targets, standard `json` struct tags are honoured via encoding/json.
func (dec *Decoder) Decode(v any) error {
	if dec.err != nil {
		return dec.err
	}

	err := dec.readValue()
	if err != nil {
		return err
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return errors.New("json5: Decode requires a non-nil pointer")
	}

	parsed, err := parseJSON5(dec.buf)
	if err != nil {
		return err
	}

	elem := rv.Elem()

	// Fast path: only empty interfaces can safely accept any parsed value.
	if elem.Kind() == reflect.Interface && elem.Type().NumMethod() == 0 {
		if parsed == nil {
			elem.Set(reflect.Zero(elem.Type()))
		} else {
			elem.Set(reflect.ValueOf(parsed))
		}
		return nil
	}

	// Fast path: direct type match for common untyped containers.
	switch target := v.(type) {
	case *map[string]any:
		m, ok := parsed.(map[string]any)
		if !ok {
			return fmt.Errorf("json5: cannot decode %T into *map[string]any", parsed)
		}
		*target = m
		return nil
	case *[]any:
		a, ok := parsed.([]any)
		if !ok {
			return fmt.Errorf("json5: cannot decode %T into *[]any", parsed)
		}
		*target = a
		return nil
	case *string:
		s, ok := parsed.(string)
		if !ok {
			return fmt.Errorf("json5: cannot decode %T into *string", parsed)
		}
		*target = s
		return nil
	case *bool:
		b, ok := parsed.(bool)
		if !ok {
			return fmt.Errorf("json5: cannot decode %T into *bool", parsed)
		}
		*target = b
		return nil
	case *int:
		n, ok := parsed.(int)
		if !ok {
			return fmt.Errorf("json5: cannot decode %T into *int", parsed)
		}
		*target = n
		return nil
	case *float64:
		f, ok := parsed.(float64)
		if !ok {
			// int → float64 promotion
			if n, ok2 := parsed.(int); ok2 {
				*target = float64(n)
				return nil
			}
			return fmt.Errorf("json5: cannot decode %T into *float64", parsed)
		}
		*target = f
		return nil
	}

	// Slow path for structs and other complex types: re-encode the generic
	// tree as standard JSON, then let encoding/json decode into the target.
	// This honours `json` struct tags automatically.
	jsonBytes, err := json.Marshal(parsed)
	if err != nil {
		return fmt.Errorf("json5: intermediate marshal failed: %w", err)
	}
	if err := json.Unmarshal(jsonBytes, v); err != nil {
		return fmt.Errorf("json5: decode into %T failed: %w", v, err)
	}
	return nil
}

func (dec *Decoder) readValue() (err error) {
	dec.buf, err = io.ReadAll(dec.r)
	if err != nil {
		dec.err = err
	}
	return
}
