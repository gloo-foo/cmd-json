package pluck_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	jsoncmd "github.com/gloo-foo/cmd-json"
	"github.com/gloo-foo/cmd-json/pluck"
)

func TestPluck(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
		fields  []jsoncmd.Field
	}{
		{name: "the named fields", fields: []jsoncmd.Field{"b", "a"}, input: "{\"a\":1.0,\"b\":{\"c\":null},\"c\":3}\n", want: "{\"a\":1.0,\"b\":{\"c\":null}}\n"},
		{name: "K1 a missing field", fields: []jsoncmd.Field{"a", "x"}, input: "{\"a\":null}\n", want: "{\"a\":null}\n"},
		{name: "K2 none of the fields", fields: []jsoncmd.Field{"x"}, input: "{\"a\":1}\n{}\n{\"x\":2}\n", want: "{\"x\":2}\n"},
		{name: "K2 not an object", fields: []jsoncmd.Field{"x"}, input: "[1]\nnull\n\"x\"\n"},
		{name: "K2 no names", input: "{\"a\":1}\n"},
		{name: "not JSON", fields: []jsoncmd.Field{"x"}, input: "nope\n", wantErr: jsoncmd.ErrDecode},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(pluck.Pluck(tt.fields...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
