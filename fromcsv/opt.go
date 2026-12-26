package fromcsv

import (
	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/record"
)

// Option is one setting of [FromCsv]. The options are [Delimiter],
// [FromCSVWithoutHeader], [FromCSVWithHeader], [FromCSVTrim] and [FromCSVNoTrim].
type Option = gloo.Option[Settings]

// Delimiter is the character between two fields. Default: a comma.
type Delimiter rune

type (
	fromCSVNoHeader   bool
	fromCSVTrimSpaces bool
)

const (
	// FromCSVWithHeader takes the names of the fields from the first row. It is the default.
	FromCSVWithHeader fromCSVNoHeader = false
	// FromCSVWithoutHeader makes the first row data. The names are col1, col2 and so on.
	FromCSVWithoutHeader fromCSVNoHeader = true
	// FromCSVNoTrim keeps the white space at the start of a field. It is the default.
	FromCSVNoTrim fromCSVTrimSpaces = false
	// FromCSVTrim removes the white space at the start of each field.
	FromCSVTrim fromCSVTrimSpaces = true
)

// Settings is what the options of one [FromCsv] call select.
type Settings struct {
	delimiter    Delimiter
	isHeaderless record.Headerless
	isTrimmed    fromCSVTrimSpaces
}

// Configure sets the delimiter.
func (v Delimiter) Configure(s Settings) Settings { s.delimiter = v; return s }

// Configure sets whether the first row is data.
func (v fromCSVNoHeader) Configure(s Settings) Settings {
	s.isHeaderless = record.Headerless(v)
	return s
}

// Configure sets whether fields lose the white space at their start.
func (v fromCSVTrimSpaces) Configure(s Settings) Settings { s.isTrimmed = v; return s }
