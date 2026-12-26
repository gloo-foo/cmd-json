// Package fromtoml provides a command that turns TOML into JSON.
package fromtoml

import (
	"bytes"
	"time"

	"github.com/BurntSushi/toml"
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

// FromToml makes one JSON object from a TOML document.
//
//   - M1: The output is one line with the full document. An empty document is {}.
//   - M2: A date or a time is a string. If the document gives no time zone, neither does the
//     string. The result does not depend on the time zone of the computer.
//   - M3: An input that is not TOML fails with ErrTOML. An infinite number, or one that is
//     not a number, fails with ErrJSON.
func FromToml() gloo.Command[[]byte, []byte] {
	return patterns.Aggregate(func(lines [][]byte) ([]byte, error) {
		document := map[string]any{}
		if err := toml.Unmarshal(bytes.Join(lines, []byte{'\n'}), &document); err != nil {
			return nil, ErrTOML.With(err)
		}
		return jsontext.Encode(withoutZones(document))
	})
}

// withoutZones returns value with each date or time that has no time zone as a string.
func withoutZones(value any) any {
	switch v := value.(type) {
	case map[string]any:
		inTable(v)
	case []map[string]any:
		for _, table := range v {
			inTable(table)
		}
	case []any:
		for i, element := range v {
			v[i] = withoutZones(element)
		}
	case time.Time:
		return local(v)
	}
	return value
}

// inTable applies [withoutZones] to each value of a table.
func inTable(table map[string]any) {
	for key, value := range table {
		table[key] = withoutZones(value)
	}
}

// local returns t as a string without its time zone. The toml package marks a value that
// has no time zone with the name of its location. Any other time stays as it is.
func local(t time.Time) any {
	switch t.Location().String() {
	case "datetime-local":
		return t.Format("2006-01-02T15:04:05.999999999")
	case "date-local":
		return t.Format(time.DateOnly)
	case "time-local":
		return t.Format("15:04:05.999999999")
	}
	return t
}
