// Package selectcmd provides a command that selects JSON values.
package selectcmd

import (
	gloo "github.com/gloo-foo/framework"

	jsoncmd "github.com/gloo-foo/cmd-json"
)

// Select keeps the values for which condition is true, as jq 'select(...)' does.
func Select(condition Condition) gloo.Command[[]byte, []byte] {
	return jsoncmd.Process(func(value jsoncmd.Value) (jsoncmd.Value, bool, error) {
		return value, condition(value), nil
	})
}
