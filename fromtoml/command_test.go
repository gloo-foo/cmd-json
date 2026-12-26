package fromtoml_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	"github.com/gloo-foo/cmd-json/fromtoml"
)

func TestFromToml(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
	}{
		{name: "M1 a document", input: "a = 9007199254740993\nb = \"<x>\"\n[c]\nd = [1.5, true]\n", want: "{\"a\":9007199254740993,\"b\":\"<x>\",\"c\":{\"d\":[1.5,true]}}\n"},
		{name: "M1 no input", want: "{}\n"},
		{name: "M2 times without a zone", input: "d = 1979-05-27\nt = 07:32:00.5\ndt = 1979-05-27T07:32:00.999\n", want: "{\"d\":\"1979-05-27\",\"dt\":\"1979-05-27T07:32:00.999\",\"t\":\"07:32:00.5\"}\n"},
		{name: "M2 times with a zone", input: "a = 1979-05-27T07:32:00Z\nb = 1979-05-27T00:32:00-07:00\n", want: "{\"a\":\"1979-05-27T07:32:00Z\",\"b\":\"1979-05-27T00:32:00-07:00\"}\n"},
		{name: "M2 times in arrays and tables", input: "a = [[1979-05-27]]\n[[b]]\nc = 07:32:00\n[[b]]\n[b.d]\ne = 1979-05-27\n", want: "{\"a\":[[\"1979-05-27\"]],\"b\":[{\"c\":\"07:32:00\"},{\"d\":{\"e\":\"1979-05-27\"}}]}\n"},
		{name: "M3 not TOML", input: "a = b = c\n", wantErr: fromtoml.ErrTOML},
		{name: "M3 an infinite number", input: "a = inf\n", wantErr: fromtoml.ErrJSON},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(fromtoml.FromToml(), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
