package fromcsv

import (
	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/record"
)

const (
	// ErrCSV is the error of an input that is not CSV, or of a delimiter that CSV cannot
	// have.
	ErrCSV gloo.Error = "csv"
	// ErrDuplicateName is the error of a row with two fields of the same name.
	ErrDuplicateName = record.ErrDuplicateName
)
