// Package record turns the rows of a table into JSON objects.
package record

import (
	"strconv"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

// ErrDuplicateName is the error of a row with two fields of the same name.
const ErrDuplicateName gloo.Error = "json: two fields have the same name"

// Row is the fields of one row.
type Row []string

// Headerless is whether the first row is data.
type Headerless bool

// column is a position in a row, from 0.
type column int

// Objects returns the command that makes one JSON object from each row.
//
//   - R1: The first row has the names of the fields. If isHeaderless, there are no names,
//     and the first row is data.
//   - R2: A field without a name, or with an empty one, has the name "col" and its
//     position from 1.
//   - R3: The object of a short row has no fields for the missing ones.
//   - R4: A row with two fields of the same name fails with ErrDuplicateName.
func Objects(isHeaderless Headerless) gloo.Command[Row, []byte] {
	return patterns.StatefulFilterMap(func() func(Row) ([]byte, bool, error) {
		var names Row
		hasNames := bool(isHeaderless)
		return func(row Row) ([]byte, bool, error) {
			if !hasNames {
				names, hasNames = row, true
				return nil, false, nil
			}
			text, err := names.object(row)
			return text, true, err
		}
	})
}

// object returns the JSON object of one row of data.
func (names Row) object(row Row) ([]byte, error) {
	fields := make(map[string]string, len(row))
	for i, text := range row {
		name := names.name(column(i))
		if _, isUsed := fields[name]; isUsed {
			return nil, ErrDuplicateName.With(nil, name)
		}
		fields[name] = text
	}
	return jsontext.Encode(fields)
}

// name returns the name of the field at position i.
func (names Row) name(i column) string {
	if int(i) < len(names) && names[i] != "" {
		return names[i]
	}
	return "col" + strconv.Itoa(int(i)+1)
}
