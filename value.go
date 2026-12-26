package command

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

// Value is a decoded JSON value: a map[string]any, []any, string, [json.Number], bool or
// nil. A json.Number has the text of the number, so a number of any size stays exact.
type Value = any

// Field is one key of a JSON object.
type Field string

// exact returns a decoder of text that keeps the text of each number.
func exact(text []byte) *json.Decoder {
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()
	return decoder
}

// decode returns each value of the decoder's text. Only white space separates them.
func decode(decoder *json.Decoder) ([]Value, error) {
	var values []Value
	for {
		var value Value
		err := decoder.Decode(&value)
		if errors.Is(err, io.EOF) {
			return values, nil
		}
		if err != nil {
			return nil, ErrDecode.With(err)
		}
		values = append(values, value)
	}
}

// elements returns the elements of the only value if it is an array, else values.
func elements(values []Value) []Value {
	if len(values) == 1 {
		if array, isArray := values[0].([]Value); isArray {
			return array
		}
	}
	return values
}

// encode returns one line for each value.
func encode(values []Value) ([][]byte, error) {
	lines := make([][]byte, 0, len(values))
	for _, value := range values {
		line, err := jsontext.Encode(value)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}
