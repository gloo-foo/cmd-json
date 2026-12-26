package selectcmd_test

import (
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	jsoncmd "github.com/gloo-foo/cmd-json"
	selectcmd "github.com/gloo-foo/cmd-json/select"
)

func TestSelect(t *testing.T) {
	const objects = "{\"n\":1}\n{\"n\":2,\"s\":\"x\"}\n{\"s\":null}\n[1]\n"
	n, s := selectcmd.HasField("n"), selectcmd.HasField("s")
	isNull := func(value jsoncmd.Value) bool { return value == nil }
	for _, tt := range []struct {
		condition selectcmd.Condition
		name      string
		input     run.Input
		want      string
	}{
		{name: "has a field", condition: s, input: objects, want: "{\"n\":2,\"s\":\"x\"}\n{\"s\":null}\n"},
		{name: "a condition for a field", condition: selectcmd.FieldMatches("s", isNull), input: objects, want: "{\"s\":null}\n"},
		{name: "and", condition: selectcmd.And(n, s), input: objects, want: "{\"n\":2,\"s\":\"x\"}\n"},
		{name: "and with no conditions", condition: selectcmd.And(), input: "1\n", want: "1\n"},
		{name: "or", condition: selectcmd.Or(n, s), input: objects, want: "{\"n\":1}\n{\"n\":2,\"s\":\"x\"}\n{\"s\":null}\n"},
		{name: "or with no conditions", condition: selectcmd.Or(), input: "1\n"},
		{name: "not", condition: selectcmd.Not(n), input: objects, want: "{\"s\":null}\n[1]\n"},
		{name: "E1 a string", condition: selectcmd.FieldEquals("n", "1"), input: "{\"n\":1}\n{\"n\":\"1\"}\n{\"n\":{}}\n{\"n\":[]}\n{\"n\":null}\n{}\n", want: "{\"n\":\"1\"}\n"},
		{name: "E1 a bool", condition: selectcmd.FieldEquals("n", true), input: "{\"n\":true}\n{\"n\":false}\n{\"n\":1}\n{\"n\":\"true\"}\n", want: "{\"n\":true}\n"},
		{name: "E2 an int", condition: selectcmd.FieldEquals("n", 30), input: "{\"n\":30}\n{\"n\":30.0}\n{\"n\":3e1}\n{\"n\":31}\n{\"n\":30.1}\n{\"n\":\"30\"}\n{\"n\":1e999999999999}\n", want: "{\"n\":30}\n{\"n\":30.0}\n{\"n\":3e1}\n"},
		{name: "E2 a large int64", condition: selectcmd.FieldEquals("n", int64(9007199254740993)), input: "{\"n\":9007199254740992}\n{\"n\":9007199254740993}\n{\"n\":9007199254740993.0}\n", want: "{\"n\":9007199254740993}\n{\"n\":9007199254740993.0}\n"},
		{name: "E3 a float64", condition: selectcmd.FieldEquals("n", 0.1), input: "{\"n\":0.1}\n{\"n\":0.10}\n{\"n\":1e-1}\n{\"n\":0.2}\n{\"n\":0.05}\n{\"n\":1e999}\n", want: "{\"n\":0.1}\n{\"n\":0.10}\n{\"n\":1e-1}\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(selectcmd.Select(tt.condition), tt.input)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
