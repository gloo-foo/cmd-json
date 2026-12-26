// Package pluck provides a command that keeps the named fields of JSON objects.
package pluck

import (
	gloo "github.com/gloo-foo/framework"

	jsoncmd "github.com/gloo-foo/cmd-json"
)

// Pluck keeps only the named fields of each object, as jq '{name, age}' does.
//
//   - K1: A field that an object does not have is not in its result.
//   - K2: An object with none of the fields has no output, and neither does a value that
//     is not an object.
func Pluck(fields ...jsoncmd.Field) gloo.Command[[]byte, []byte] {
	return jsoncmd.Process(func(value jsoncmd.Value) (jsoncmd.Value, bool, error) {
		object, _ := value.(map[string]any)
		result := make(map[string]any, len(fields))
		for _, field := range fields {
			if member, isPresent := object[string(field)]; isPresent {
				result[string(field)] = member
			}
		}
		return result, len(result) > 0, nil
	})
}
