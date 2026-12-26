// Package alias provides unprefixed names for the json command's public API.
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-json"
)

// JSON writes each value on its own line, compact and with sorted keys.
func JSON() gloo.Command[[]byte, []byte] { return command.JSON() }

// Decode puts each value of a JSON text on its own line.
func Decode() gloo.Command[[]byte, []byte] { return command.Decode() }

// Process runs a function for each value.
func Process(p command.Processor) gloo.Command[[]byte, []byte] { return command.Process(p) }

// Query runs a cirql query.
func Query(q QueryScript) gloo.Command[[]byte, []byte] { return command.Query(q) }

// QueryScript is the source text of a cirql pipeline query.
type QueryScript = command.QueryScript
