package fromtsv

import (
	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/record"
)

// Option is one setting of [FromTsv]. The options are [FromTSVWithoutHeader],
// [FromTSVWithHeader], [FromTSVTrim] and [FromTSVNoTrim].
type Option = gloo.Option[Settings]

type (
	fromTSVNoHeader   bool
	fromTSVTrimSpaces bool
)

const (
	// FromTSVWithHeader takes the names of the fields from the first row. It is the default.
	FromTSVWithHeader fromTSVNoHeader = false
	// FromTSVWithoutHeader makes the first row data. The names are col1, col2 and so on.
	FromTSVWithoutHeader fromTSVNoHeader = true
	// FromTSVNoTrim keeps the white space at the start of a field. It is the default.
	FromTSVNoTrim fromTSVTrimSpaces = false
	// FromTSVTrim removes the white space at the start of each field.
	FromTSVTrim fromTSVTrimSpaces = true
)

// Settings is what the options of one [FromTsv] call select.
type Settings struct {
	isHeaderless record.Headerless
	isTrimmed    fromTSVTrimSpaces
}

// Configure sets whether the first row is data.
func (v fromTSVNoHeader) Configure(s Settings) Settings {
	s.isHeaderless = record.Headerless(v)
	return s
}

// Configure sets whether fields lose the white space at their start.
func (v fromTSVTrimSpaces) Configure(s Settings) Settings { s.isTrimmed = v; return s }
