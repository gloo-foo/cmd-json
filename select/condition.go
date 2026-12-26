package selectcmd

import (
	"encoding/json"
	"math/big"
	"slices"

	jsoncmd "github.com/gloo-foo/cmd-json"
)

// Condition is whether to select a value.
type Condition func(value jsoncmd.Value) bool

// Scalar is a Go value that [FieldEquals] can compare with a JSON value.
type Scalar interface {
	string | bool | int | int64 | float64
}

// HasField is true for an object that has the field.
func HasField(field jsoncmd.Field) Condition {
	return FieldMatches(field, func(jsoncmd.Value) bool { return true })
}

// FieldEquals is true for an object whose field has the expected value.
//
//   - E1: A string or a bool equals only a value of its own type.
//   - E2: An integer equals each number of the same size: 30 equals 30, 30.0 and 3e1.
//   - E3: A float64 equals each number whose nearest float64 it is.
func FieldEquals[T Scalar](field jsoncmd.Field, expected T) Condition {
	return FieldMatches(field, func(value jsoncmd.Value) bool {
		number, isNumber := value.(json.Number)
		if !isNumber {
			return value == any(expected)
		}
		return equals(number, expected)
	})
}

// equals compares a JSON number with a Go value.
func equals(number json.Number, expected any) bool {
	switch want := expected.(type) {
	case int:
		return equals(number, int64(want))
	case int64:
		size, _, err := big.ParseFloat(number.String(), 10, precision, big.ToNearestEven)
		return err == nil && size.Cmp(new(big.Float).SetInt64(want)) == 0
	case float64:
		size, err := number.Float64()
		return err == nil && size == want
	}
	return false
}

// precision is the number of bits that a JSON number has when it is compared with an
// integer.
const precision = 256

// FieldMatches is true for an object that has the field, if condition is true for the
// value of the field.
func FieldMatches(field jsoncmd.Field, condition Condition) Condition {
	return func(value jsoncmd.Value) bool {
		object, _ := value.(map[string]any)
		member, isPresent := object[string(field)]
		return isPresent && condition(member)
	}
}

// And is true if each condition is true.
func And(conditions ...Condition) Condition {
	return func(value jsoncmd.Value) bool {
		return !slices.ContainsFunc(conditions, func(c Condition) bool { return !c(value) })
	}
}

// Or is true if at least one condition is true.
func Or(conditions ...Condition) Condition {
	return func(value jsoncmd.Value) bool {
		return slices.ContainsFunc(conditions, func(c Condition) bool { return c(value) })
	}
}

// Not is true if condition is false.
func Not(condition Condition) Condition {
	return func(value jsoncmd.Value) bool { return !condition(value) }
}
