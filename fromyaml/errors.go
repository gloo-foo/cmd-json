package fromyaml

import (
	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

const (
	// ErrYAML is the error of an input that is not YAML.
	ErrYAML gloo.Error = "yaml"
	// ErrJSON is the error of a YAML value that JSON cannot represent.
	ErrJSON = jsontext.ErrEncode
)
