package record_test

import (
	"errors"
	"testing"

	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/record"
)

func TestObjects(t *testing.T) {
	for _, tt := range []struct {
		wantErr      error
		name         string
		want         string
		rows         []record.Row
		isHeaderless record.Headerless
	}{
		{name: "R1 names", rows: []record.Row{{"a", "b"}, {"1", "2"}, {"3", "4"}}, want: "{\"a\":\"1\",\"b\":\"2\"}{\"a\":\"3\",\"b\":\"4\"}"},
		{name: "R1 no names", isHeaderless: true, rows: []record.Row{{"1", "2"}, {"3"}}, want: "{\"col1\":\"1\",\"col2\":\"2\"}{\"col1\":\"3\"}"},
		{name: "R2 fields without a name", rows: []record.Row{{"", "b"}, {"1", "2", "3"}}, want: "{\"b\":\"2\",\"col1\":\"1\",\"col3\":\"3\"}"},
		{name: "R3 a short row", rows: []record.Row{{"a", "a"}, {"1"}}, want: "{\"a\":\"1\"}"},
		{name: "R4 two equal names", rows: []record.Row{{"a", "a"}, {"1", "2"}}, wantErr: record.ErrDuplicateName},
	} {
		t.Run(tt.name, func(t *testing.T) {
			objects := record.Objects(tt.isHeaderless)
			// The second run shows that a run leaves no names for the next one.
			for range 2 {
				lines, err := gloo.From(t.Context(), gloo.SliceSource(tt.rows), objects).Collect()
				got := ""
				for _, line := range lines {
					got += string(line)
				}
				if !errors.Is(err, tt.wantErr) || got != tt.want {
					t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
				}
			}
		})
	}
}
