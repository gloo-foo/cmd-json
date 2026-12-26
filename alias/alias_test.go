package alias_test

import (
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-json"
	"github.com/gloo-foo/cmd-json/alias"
)

// A name that is bound to a wrong function compiles, so each case has an output that only
// the right function gives.
func TestAlias(t *testing.T) {
	const query alias.QueryScript = "filter .n > 1"
	null := func(command.Value) (command.Value, bool, error) { return nil, true, nil }
	for _, tt := range []struct {
		cmd  gloo.Command[[]byte, []byte]
		name string
		want string
	}{
		{name: "JSON", cmd: alias.JSON(), want: "[{\"n\":1},{\"n\":2}]\n"},
		{name: "Decode", cmd: alias.Decode(), want: "{\"n\":1}\n{\"n\":2}\n"},
		{name: "Process", cmd: alias.Process(null), want: "null\n"},
		{name: "Query", cmd: alias.Query(query), want: "{\"n\":2}\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(tt.cmd, "[{\"n\": 1}, {\"n\": 2}]\n")
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
