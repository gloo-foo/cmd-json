package fromcsv_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	"github.com/gloo-foo/cmd-json/fromcsv"
)

func TestFromCsv(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
		options []fromcsv.Option
	}{
		{name: "C1 names", input: "name,age\nAl,30\nBo,\n", want: "{\"age\":\"30\",\"name\":\"Al\"}\n{\"age\":\"\",\"name\":\"Bo\"}\n"},
		{name: "C1 no names", options: []fromcsv.Option{fromcsv.FromCSVWithoutHeader}, input: "Al,30\nBo\n", want: "{\"col1\":\"Al\",\"col2\":\"30\"}\n{\"col1\":\"Bo\"}\n"},
		{name: "C1 the last option", options: []fromcsv.Option{fromcsv.FromCSVWithoutHeader, fromcsv.FromCSVWithHeader}, input: "a\n1\n", want: "{\"a\":\"1\"}\n"},
		{name: "C1 only names", input: "a,b\n"},
		{name: "C2 more fields than names", input: "a,b\n1,2,3,4\n", want: "{\"a\":\"1\",\"b\":\"2\",\"col3\":\"3\",\"col4\":\"4\"}\n"},
		{name: "C2 an empty name", input: "a,,c\n1,2,3\n", want: "{\"a\":\"1\",\"c\":\"3\",\"col2\":\"2\"}\n"},
		{name: "C3 a short row", input: "a,b\n1\n", want: "{\"a\":\"1\"}\n"},
		{name: "C4 quoted fields", input: "a,b\n\"x, \"\"y\"\"\nz\",<2>\n", want: "{\"a\":\"x, \\\"y\\\"\\nz\",\"b\":\"<2>\"}\n"},
		{name: "C4 empty lines", input: "\na\r\n\r\n1\r\n\n", want: "{\"a\":\"1\"}\n"},
		{name: "C5 names that are the same", input: "a,a\n1,2\n", wantErr: fromcsv.ErrDuplicateName},
		{name: "C5 a name that is a position", input: "a,col3\n1,2,3\n", wantErr: fromcsv.ErrDuplicateName},
		{name: "C5 not CSV", input: "a\n\"x\n", wantErr: fromcsv.ErrCSV},
		{name: "C5 a wrong delimiter", options: []fromcsv.Option{fromcsv.Delimiter(0x22)}, input: "a\n", wantErr: fromcsv.ErrCSV},
		{name: "a delimiter", options: []fromcsv.Option{fromcsv.Delimiter(0x7c)}, input: "a|b\n1|2,3\n", want: "{\"a\":\"1\",\"b\":\"2,3\"}\n"},
		{name: "white space", input: "a, b\n 1,2\n", want: "{\" b\":\"2\",\"a\":\" 1\"}\n"},
		{name: "trimmed", options: []fromcsv.Option{fromcsv.FromCSVTrim}, input: "a, b\n 1,2 \n", want: "{\"a\":\"1\",\"b\":\"2 \"}\n"},
		{name: "not trimmed", options: []fromcsv.Option{fromcsv.FromCSVTrim, fromcsv.FromCSVNoTrim}, input: "a\n 1\n", want: "{\"a\":\" 1\"}\n"},
		{name: "no input"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(fromcsv.FromCsv(tt.options...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
