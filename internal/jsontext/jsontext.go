// Package jsontext writes values as JSON text, for each command of this module.
package jsontext

import (
	"bytes"
	"encoding/json"

	gloo "github.com/gloo-foo/framework"
)

// ErrEncode is the error of a value that JSON cannot represent.
const ErrEncode gloo.Error = "json: no JSON form"

// Encode returns the compact JSON text of value.
//
//   - J1: The keys of an object are in byte order.
//   - J2: The characters <, > and & stay as they are.
//   - J3: A value without a JSON form fails with ErrEncode. An example is an infinite
//     number.
func Encode(value any) ([]byte, error) {
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, ErrEncode.With(err)
	}
	return bytes.TrimSuffix(text.Bytes(), []byte{'\n'}), nil
}
