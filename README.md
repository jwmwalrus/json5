# The JSON5 Data Interchange Format, for Go

This is a simple JSON5 parser (and tokenizer if the parser is not good enough) implemented in Go. It is a permanent fork of [shoobyban/json5](https://github.com/shoobyban/json5), with the idea of removing its TinyGo-related restrictions.

It supports the JSON5 specification, including unquoted keys, escape sequences in strings, booleans, `null`, and hexadecimal numbers.

## Features

- **JSON5 Tokenizer**:
  - Handles basic JSON5 syntax: braces, brackets, commas, colons.
  - Supports line (`//`) and block (`/* ... */`) comments.
  - Recognizes strings, numbers, booleans (`true`, `false`), and `null` (returns `nil`).
  - Supports unquoted keys in objects, including keyword-style keys such as `true`, `false`, `null`, `Infinity`, and `NaN`.
  - Parses escape sequences in strings, including `\n`, `\t`, `\\`, etc.
  - Parses hexadecimal numbers (e.g., `0x1E`).
  - Parses Unicode escape sequences in strings (e.g., `\u{1F600}`, `\U0X1F4A9`).
  - Rejects empty or comment-only documents and unterminated quoted strings as invalid input.


## encoding/json-Compatible API

This library provides the familiar `encoding/json` signatures for marshaling/unmarshaling, as well as Decoder and Encoder types. Unmarshaling/Decoding accept  `[]byte` and `io.reader` values and decode into typed Go values, including structs with `json` tags.

### Unmarshal

```go
type Config struct {
    Host string `json:"host"`
    Port int    `json:"port"`
}

var cfg Config
err := json5.Unmarshal([]byte(`{
    // server settings
    host: "localhost",
    port: 8080,
}`), &cfg)
// cfg.Host == "localhost", cfg.Port == 8080
```

`Unmarshal` supports `*any`, `*map[string]any`, `*[]any`, scalar pointers (`*string`, `*bool`, `*int`, `*float64`), and structs (via `encoding/json` round-trip).

### Decoder

```go
type Config struct {
    Host string `json:"host"`
    Port int    `json:"port"`
}

var cfg Config
dec := json5.NewDecoder(strings.NewReader(`{
    // server settings
    host: "localhost",
    port: 8080,
}`))
err := dec.Decode(&cfg)
// cfg.Host == "localhost", cfg.Port == 8080
```

`Decoder.Decode` supports `*any`, `*map[string]any`, `*[]any`, scalar pointers (`*string`, `*bool`, `*int`, `*float64`), and structs (via `encoding/json` round-trip).

### Marshal / MarshalIndent

```go
m := map[string]any{"name": "Alice", "active": true}

// Compact:

bv, err := json5.Marshal(m)
// bv == []byte(`{active: true, name: "Alice"}`)

// Indented:

bv, err = json5.MarshalIndent(m, "", "  ")
// bv == []byte("{\n  active: true,\n  name: \"Alice\",\n}")

// Struct:

s := struct{
    Name string `json:"name"`
    Active bool `json:"active"`
}{
    Name: "Alice",
    Active: true,
}

bv, err = json5.Marshal(s)
// bv == []byte(`{name: "Alice", active: true}`)
```

### Encoder

```go
data := map[string]any{"name": "Alice", "active": true}

// Compact:

var buf bytes.Buffer
enc := json5.NewEncoder(&buf)
err := enc.Encode(data)
// buf.String() == `{active: true, name: "Alice"}`

// Indented:

var bufInd bytes.Buffer
encInd := json5.NewEncoder(&bufInd)
encInd.SetIndent("", "  ")
err = encInd.Encode(data)
// bufInd.String() == []byte("{\n  active: true,\n  name: \"Alice\",\n}")
```

### Valid

```go
json5.Valid([]byte(`{key: "value",}`))  // true  (trailing comma OK)
json5.Valid([]byte(`{key: }`))          // false
json5.Valid([]byte(``))                 // false
json5.Valid([]byte(`// comment only`))  // false
```


## Tokenizer

```go
package main

import (
	"fmt"

	"github.com/jwmwalrus/json5"
)

func main() {
	input := `
    {
        // Single-line comment
        "key1": "value1",
        'key2': 'value2',
        key4: 0x1E,
        keyFive: "Hello, \u{0x1F600}world!",
    }`
	tokens := json5.Tokenize(input)
	for _, token := range tokens {
		fmt.Printf("Type: %d, Value: %s\n", token.Type, token.Value)
	}
}
```
Output:
```
Type: 0, Value: {
Type: 11, Value: // Single-line comment
Type: 6, Value: key1
Type: 4, Value: :
Type: 6, Value: value1
Type: 5, Value: ,
Type: 6, Value: key2
Type: 4, Value: :
Type: 6, Value: value2
Type: 5, Value: ,
Type: 6, Value: key4
Type: 4, Value: :
Type: 7, Value: 0x1E
Type: 5, Value: ,
Type: 6, Value: keyFive
Type: 4, Value: :
Type: 6, Value: Hello, 😀world!
Type: 5, Value: ,
Type: 1, Value: }
```

## License

This project is licensed under the MIT License.

## Acknowledgments

- [shoobyban/json5](https://github.com/shoobyban/json5})
- [JSON5](https://json5.org/)
