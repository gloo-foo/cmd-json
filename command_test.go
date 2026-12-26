package command_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-json"
)

const errProcessor gloo.Error = "processor"

// adults keeps the objects with an age of at least 18.
func adults(value command.Value) (command.Value, bool, error) {
	object, _ := value.(map[string]any)
	age, isNumber := object["age"].(interface{ Int64() (int64, error) })
	if !isNumber {
		return nil, false, nil
	}
	years, err := age.Int64()
	return value, years >= 18, err
}

func TestCommands(t *testing.T) {
	double := func(v command.Value) (command.Value, bool, error) { return []command.Value{v, v}, true, nil }
	fail := func(command.Value) (command.Value, bool, error) { return nil, false, errProcessor }
	channel := func(command.Value) (command.Value, bool, error) { return make(chan int), true, nil }
	for _, tt := range []struct {
		cmd     gloo.Command[[]byte, []byte]
		wantErr error
		name    string
		input   testable.Input
		want    string
	}{
		{name: "P1 one value on a line", cmd: command.JSON(), input: "{\"b\": 2, \"a\": [1, null]}\n\"x\"\ntrue\n", want: "{\"a\":[1,null],\"b\":2}\n\"x\"\ntrue\n"},
		{name: "P1 more values on a line", cmd: command.JSON(), input: "1 [2]{} null\n", want: "1\n[2]\n{}\nnull\n"},
		{name: "P1 empty lines", cmd: command.JSON(), input: "1\n\n \t\r\n2\r\n", want: "1\n2\n"},
		{name: "P1 no input", cmd: command.JSON()},
		{name: "P2 selected values", cmd: command.Process(adults), input: "{\"age\":30}\n{\"age\":12}\n5\n{\"age\":18}\n", want: "{\"age\":30}\n{\"age\":18}\n"},
		{name: "P2 changed values", cmd: command.Process(double), input: "1\n\"a\"\n", want: "[1,1]\n[\"a\",\"a\"]\n"},
		{name: "P3 numbers", cmd: command.JSON(), input: "12345678901234567890\n1.0\n-0\n1e999\n0.10\n1E2\n", want: "12345678901234567890\n1.0\n-0\n1e999\n0.10\n1E2\n"},
		{name: "P3 characters of HTML", cmd: command.JSON(), input: "\"<a & b>\"\n\"\\u003c\"\n", want: "\"<a & b>\"\n\"<\"\n"},
		{name: "P5 not JSON", cmd: command.JSON(), input: "nope\n", wantErr: command.ErrDecode},
		{name: "P5 a value that does not end", cmd: command.JSON(), input: "[1,\n2]\n", wantErr: command.ErrDecode},
		{name: "P5 no JSON form", cmd: command.Process(channel), input: "1\n", wantErr: command.ErrEncode},
		{name: "P5 the error of the processor", cmd: command.Process(fail), input: "1\n", wantErr: errProcessor},
		{name: "D a document with more lines", cmd: command.Decode(), input: "{\n \"b\": 1,\n \"a\": 2.0\n}\n", want: "{\"a\":2.0,\"b\":1}\n"},
		{name: "D more values", cmd: command.Decode(), input: "{\"a\":1} [2]\n3\n", want: "{\"a\":1}\n[2]\n3\n"},
		{name: "D numbers on two lines", cmd: command.Decode(), input: "1\n2\n", want: "1\n2\n"},
		{name: "D no input", cmd: command.Decode()},
		{name: "D1 one array", cmd: command.Decode(), input: "[\n1,\n[2],\n\"c\"]\n", want: "1\n[2]\n\"c\"\n"},
		{name: "D1 an empty array", cmd: command.Decode(), input: "[]\n"},
		{name: "D1 two arrays", cmd: command.Decode(), input: "[1] [2]\n", want: "[1]\n[2]\n"},
		{name: "D2 not JSON", cmd: command.Decode(), input: "1\n{nope\n", wantErr: command.ErrDecode},
		{name: "Q1 the values of the lines", cmd: command.Query("filter .n > 1 | map { n: .n }"), input: "{\"n\":1}\n{\"n\":2,\"x\":0}\n", want: "{\"n\":2}\n"},
		{name: "Q1 the elements of an array", cmd: command.Query("filter .n >= 2"), input: "[{\"n\":1},\n{\"n\":2},{\"n\":3}]\n", want: "{\"n\":2}\n{\"n\":3}\n"},
		{name: "Q1 no input, an empty array", cmd: command.Query("reduce sum(.v)"), input: "[]\n", want: "null\n"},
		{name: "Q1 no input", cmd: command.Query("reduce sum(.v)"), want: "null\n"},
		{name: "Q2 the form of the output", cmd: command.Query("map { s: .s }"), input: "{\"s\":\"<\"}\n", want: "{\"s\":\"<\"}\n"},
		{name: "Q3 a number keeps its text", cmd: command.Query("filter .n > 0"), input: "{\"n\":18446744073709551615}\n{\"n\":1.10}\n", want: "{\"n\":18446744073709551615}\n{\"n\":1.10}\n"},
		{name: "Q3 an exact calculation", cmd: command.Query("reduce sum(.n)"), input: "{\"n\":9007199254740993}\n{\"n\":1}\n", want: "9007199254740994\n"},
		{name: "Q3 a calculation above int64", cmd: command.Query("reduce sum(.n)"), input: "{\"n\":9223372036854775807}\n{\"n\":1}\n", want: "9223372036854776000\n"},
		{name: "Q3 a result out of range", cmd: command.Query("map { n: .n * 10 }"), input: "{\"n\":1e308}\n", wantErr: command.ErrQuery},
		{name: "Q4 a wrong query", cmd: command.Query("map {"), input: "nope\n", wantErr: command.ErrQuery},
		{name: "Q4 a query that fails", cmd: command.Query("sort .n"), input: "{\"n\":\"x\"}\n{\"n\":1}\n", wantErr: command.ErrQuery},
		{name: "Q not JSON", cmd: command.Query("filter .a"), input: "nope\n", wantErr: command.ErrDecode},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(tt.cmd, tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// P4: each line has its results before the command needs the next line. The input here
// has no end, and the consumer stops after the first result.
func TestProcessSendsEachLineAsItArrives(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	endless := gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, _ func(error)) {
		for send([]byte("1")) {
		}
	})
	lines, err := gloo.Pipe(command.JSON(), patterns.Take[[]byte](1)).Execute(ctx, endless).Collect()
	if err != nil || len(lines) != 1 || string(lines[0]) != "1" {
		t.Fatalf("got %q, %v", lines, err)
	}
}

// The error of a wrong input has the cause, with the position in the text.
func TestErrDecodeHasTheCause(t *testing.T) {
	_, err := testable.Test(command.Decode(), "[1,\n}\n")
	var cause *json.SyntaxError
	if !errors.As(err, &cause) || cause.Offset != 5 {
		t.Fatalf("got %v", err)
	}
}

func FuzzDecode(f *testing.F) {
	for _, text := range []string{"", "[1,2]", "{\"b\":1,\"a\":[]}", "1 2", "\"\\ud800\"", "1e999", "\"\xff\"", "nope"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		once, err := testable.Test(command.JSON(), testable.Input(text))
		if err != nil {
			return
		}
		twice, err := testable.Test(command.JSON(), testable.Input(once))
		if err != nil || twice != once {
			t.Fatalf("%q gives %q, and that gives %q, %v", text, once, twice, err)
		}
	})
}
