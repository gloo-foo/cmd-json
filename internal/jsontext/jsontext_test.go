package jsontext_test

import (
	"errors"
	"math"
	"testing"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

func TestEncode(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		value   any
		name    string
		want    string
	}{
		{name: "J1 sorted keys", value: map[string]any{"b": 1, "a": []any{nil, "x\n"}}, want: "{\"a\":[null,\"x\\n\"],\"b\":1}"},
		{name: "J2 characters of HTML", value: "<a & b>", want: "\"<a & b>\""},
		{name: "J3 an infinite number", value: math.Inf(1), wantErr: jsontext.ErrEncode},
		{name: "J3 a function", value: func() {}, wantErr: jsontext.ErrEncode},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := jsontext.Encode(tt.value)
			if !errors.Is(err, tt.wantErr) || string(got) != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
