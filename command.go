// Package command provides commands for JSON values, one value on each line.
package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// newline separates the lines of a text.
var newline = []byte{'\n'}

// Processor changes one value, and selects it with isKept. An error takes the place of
// the values of its line.
type Processor func(value Value) (result Value, isKept bool, err error)

// Process runs processor for each value of the input.
//
//   - P1: A line has zero or more values, with only white space between them. Each
//     value of the output has its own line.
//   - P2: The output has the results that the processor selects, in the order of the input.
//   - P3: The output is compact, and the keys of each object are in byte order. A number
//     keeps its text.
//   - P4: Each line has its results before the command needs the next line.
//   - P5: A line that is not JSON fails with ErrDecode. A result without a JSON form
//     fails with ErrEncode.
func Process(processor Processor) gloo.Command[[]byte, []byte] {
	return patterns.Expand(func(line []byte) ([][]byte, error) {
		values, err := decode(exact(line))
		if err != nil {
			return nil, err
		}
		results, err := processor.each(values)
		if err != nil {
			return nil, err
		}
		return encode(results)
	})
}

// each returns the results that the processor selects.
func (p Processor) each(values []Value) ([]Value, error) {
	results := make([]Value, 0, len(values))
	for _, value := range values {
		result, isKept, err := p(value)
		if err != nil {
			return nil, err
		}
		if isKept {
			results = append(results, result)
		}
	}
	return results, nil
}

// JSON writes each value of the input in the form of [Process].
func JSON() gloo.Command[[]byte, []byte] {
	return Process(func(value Value) (Value, bool, error) { return value, true, nil })
}

// Decode puts each value of a JSON text on its own line, in the form of [Process]. A value
// can have more than one line of input, so Decode needs the full input first.
//
//   - D1: If the text is one array, the output has the elements of the array.
//   - D2: A text that is not JSON fails with ErrDecode, and the run has no lines.
func Decode() gloo.Command[[]byte, []byte] {
	return patterns.Accumulate(func(lines [][]byte) ([][]byte, error) {
		values, err := decode(exact(bytes.Join(lines, newline)))
		if err != nil {
			return nil, err
		}
		return encode(elements(values))
	})
}
