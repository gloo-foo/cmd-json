package command

import (
	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

const (
	// ErrDecode is the error of an input that is not JSON.
	ErrDecode gloo.Error = "json: decode"
	// ErrEncode is the error of a result that JSON cannot represent.
	ErrEncode = jsontext.ErrEncode
	// ErrQuery is the error of a query that does not parse or whose run fails.
	ErrQuery gloo.Error = "json: query"
)
