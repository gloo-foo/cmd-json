package fromyaml_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	"github.com/gloo-foo/cmd-json/fromyaml"
)

func TestFromYaml(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
	}{
		{name: "Y1 one document", input: "b: [1, null, true, <x>]\na:\n  c: |\n    t\n", want: "{\"a\":{\"c\":\"t\\n\"},\"b\":[1,null,true,\"<x>\"]}\n"},
		{name: "Y1 more documents", input: "a: 1\n---\n- 2\n---\n---\nx\n", want: "{\"a\":1}\n[2]\nnull\n\"x\"\n"},
		{name: "Y1 no input"},
		{name: "Y1 only a comment", input: "# x\n"},
		{name: "Y1 references", input: "a: &x {n: 1}\nb: *x\nc:\n  <<: *x\n  m: 2\n", want: "{\"a\":{\"n\":1},\"b\":{\"n\":1},\"c\":{\"m\":2,\"n\":1}}\n"},
		{name: "Y2 dates", input: "a: 2001-12-14\nb: &d [2001-12-14t21:59:43.10-05:00]\nc: *d\n2001-12-14: x\n", want: "{\"2001-12-14\":\"x\",\"a\":\"2001-12-14\",\"b\":[\"2001-12-14t21:59:43.10-05:00\"],\"c\":[\"2001-12-14t21:59:43.10-05:00\"]}\n"},
		{name: "Y2 keys", input: "1: a\ntrue: b\n~: c\n2.50: {0x1: d}\n", want: "{\"1\":\"a\",\"2.50\":{\"0x1\":\"d\"},\"true\":\"b\",\"~\":\"c\"}\n"},
		{name: "Y2 a reference as a key", input: "a: &x 0x1\n*x : b\n", want: "{\"0x1\":\"b\",\"a\":1}\n"},
		{name: "Y3 integers", input: "[9007199254740993, 18446744073709551615, 18446744073709551616]\n", want: "[9007199254740993,18446744073709551615,18446744073709552000]\n"},
		{name: "Y4 not YAML", input: "{ a\n", wantErr: fromyaml.ErrYAML},
		{name: "Y4 not YAML in a later document", input: "a: 1\n---\n{ a\n", wantErr: fromyaml.ErrYAML},
		{name: "Y4 two equal keys", input: "a: 1\na: 2\n", wantErr: fromyaml.ErrYAML},
		{name: "Y4 a list as a key", input: "[1]: b\n", wantErr: fromyaml.ErrYAML},
		{name: "Y4 equal keys as text", input: "1: a\n\"1\": b\n", wantErr: fromyaml.ErrYAML},
		{name: "Y4 an infinite number", input: ".inf\n", wantErr: fromyaml.ErrJSON},
		{name: "Y4 a mapping as a key", input: "{a: 1}: b\n", wantErr: fromyaml.ErrYAML},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(fromyaml.FromYaml(), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
