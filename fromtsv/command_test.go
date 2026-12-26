package fromtsv_test

import (
	"context"
	"errors"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	"github.com/gloo-foo/cmd-json/fromtsv"
)

func TestFromTsv(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
		options []fromtsv.Option
	}{
		{name: "T1 quotes", input: "a\tb\n5\" pipe\t\"x\n", want: "{\"a\":\"5\\\" pipe\",\"b\":\"\\\"x\"}\n"},
		{name: "T2 names", input: "name\tage\nAl\t30\nBo\t\n", want: "{\"age\":\"30\",\"name\":\"Al\"}\n{\"age\":\"\",\"name\":\"Bo\"}\n"},
		{name: "T2 no names", options: []fromtsv.Option{fromtsv.FromTSVWithoutHeader}, input: "Al\t30\nBo\n", want: "{\"col1\":\"Al\",\"col2\":\"30\"}\n{\"col1\":\"Bo\"}\n"},
		{name: "T2 the last option", options: []fromtsv.Option{fromtsv.FromTSVWithoutHeader, fromtsv.FromTSVWithHeader}, input: "a\n1\n", want: "{\"a\":\"1\"}\n"},
		{name: "T3 fields without a name", input: "\tb\n1\t2\t3\n", want: "{\"b\":\"2\",\"col1\":\"1\",\"col3\":\"3\"}\n"},
		{name: "T4 a short row", input: "a\tb\n1\n", want: "{\"a\":\"1\"}\n"},
		{name: "T5 line ends", input: "\r\na\tb\r\n\r\n\n1\t2\r\n", want: "{\"a\":\"1\",\"b\":\"2\"}\n"},
		{name: "T5 a row of empty fields", input: "a\tb\n\t\n", want: "{\"a\":\"\",\"b\":\"\"}\n"},
		{name: "T7 names that are the same", input: "a\ta\n1\t2\n", wantErr: fromtsv.ErrDuplicateName},
		{name: "trimmed", options: []fromtsv.Option{fromtsv.FromTSVTrim}, input: "a\t b\tc\n 1\t\t3 \n", want: "{\"a\":\"1\",\"b\":\"\",\"c\":\"3 \"}\n"},
		{name: "not trimmed", options: []fromtsv.Option{fromtsv.FromTSVTrim, fromtsv.FromTSVNoTrim}, input: "a\n 1\n", want: "{\"a\":\" 1\"}\n"},
		{name: "no input"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(fromtsv.FromTsv(tt.options...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// T6: each row has its object before the command needs the next line. The input here has
// no end, and the consumer stops after the first object.
func TestFromTsvSendsEachRowAsItArrives(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	endless := gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, _ func(error)) {
		for send([]byte("a")) {
		}
	})
	lines, err := gloo.Pipe(fromtsv.FromTsv(), patterns.Take[[]byte](1)).Execute(ctx, endless).Collect()
	if err != nil || len(lines) != 1 || string(lines[0]) != "{\"a\":\"a\"}" {
		t.Fatalf("got %q, %v", lines, err)
	}
}
