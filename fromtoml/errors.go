package fromtoml

import (
	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

const (
	// ErrTOML is the error of an input that is not TOML.
	ErrTOML gloo.Error = "toml"
	// ErrJSON is the error of a TOML value that JSON cannot represent.
	ErrJSON = jsontext.ErrEncode
)
