// Package fromcsv provides a command that turns CSV into JSON.
package fromcsv

import (
	"bytes"
	"encoding/csv"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	"github.com/gloo-foo/cmd-json/internal/record"
)

// FromCsv makes one JSON object from each row of a CSV text. Each value is a string.
//
//   - C1: The first row has the names of the fields, unless the option is
//     FromCSVWithoutHeader. The names then are col1, col2 and so on.
//   - C2: A field without a name, or with an empty one, has the name "col" and its position
//     from 1. No field is lost.
//   - C3: A short row has only the fields that it has.
//   - C4: A quoted field can have more than one line, so the command needs the full input
//     first. The command skips empty lines.
//   - C5: A row with two fields of the same name fails with ErrDuplicateName. An input
//     that is not CSV fails with ErrCSV.
func FromCsv(options ...Option) gloo.Command[[]byte, []byte] {
	settings := gloo.Configure(Settings{delimiter: ','}, options...)
	table := patterns.Aggregate(settings.parse)
	rows := patterns.Expand(func(table []record.Row) ([]record.Row, error) { return table, nil })
	return gloo.Pipe(gloo.Pipe(table, rows), record.Objects(settings.isHeaderless))
}

// parse returns the rows of the text.
func (s Settings) parse(lines [][]byte) ([]record.Row, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.Join(lines, []byte{'\n'})))
	reader.Comma = rune(s.delimiter)
	reader.TrimLeadingSpace = bool(s.isTrimmed)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, ErrCSV.With(err)
	}
	rows := make([]record.Row, len(records))
	for i, fields := range records {
		rows[i] = fields
	}
	return rows, nil
}
