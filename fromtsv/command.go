// Package fromtsv provides a command that turns TSV into JSON.
package fromtsv

import (
	"strings"
	"unicode"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	"github.com/gloo-foo/cmd-json/internal/record"
)

// FromTsv makes one JSON object from each row of a TSV text. Each value is a string.
//
//   - T1: Each line is one row, and each tab separates two fields. TSV has no quotes, so a
//     quote is a character of its field.
//   - T2: The first row has the names of the fields, unless the option is
//     FromTSVWithoutHeader. The names then are col1, col2 and so on.
//   - T3: A field without a name, or with an empty one, has the name "col" and its position
//     from 1. No field is lost.
//   - T4: A short row has only the fields that it has.
//   - T5: A carriage return at the end of a line is not part of its last field. The
//     command skips empty lines.
//   - T6: Each row has its object before the command needs the next line.
//   - T7: A row with two fields of the same name fails with ErrDuplicateName.
func FromTsv(options ...Option) gloo.Command[[]byte, []byte] {
	settings := gloo.Configure(Settings{}, options...)
	return gloo.Pipe(patterns.FilterMap(settings.row), record.Objects(settings.isHeaderless))
}

// row returns the fields of one line. An empty line is not a row.
func (s Settings) row(line []byte) (record.Row, bool, error) {
	text := strings.TrimSuffix(string(line), "\r")
	fields := strings.Split(text, "\t")
	for i := range fields {
		fields[i] = s.trim(fields[i])
	}
	return fields, text != "", nil
}

// trim removes the white space at the start of a field, if the options select it.
func (s Settings) trim(field string) string {
	if s.isTrimmed {
		return strings.TrimLeftFunc(field, unicode.IsSpace)
	}
	return field
}
