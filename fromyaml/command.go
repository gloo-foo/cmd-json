// Package fromyaml provides a command that turns YAML into JSON.
package fromyaml

import (
	"bytes"
	"errors"
	"io"
	"slices"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"gopkg.in/yaml.v3"

	"github.com/gloo-foo/cmd-json/internal/jsontext"
)

// FromYaml makes one JSON value from each document of a YAML text.
//
//   - Y1: Each document is one line, in the order of the input. An input without documents
//     has no lines.
//   - Y2: A date is a string with the text of the document, and so is each key.
//   - Y3: An integer that does not have 64 bits, and a number with a fraction, is the
//     nearest float64.
//   - Y4: An input that is not YAML fails with ErrYAML, and so does a list or a mapping as
//     a key. An infinite number, or one that is not a number, fails with ErrJSON. A failed
//     run has no lines.
func FromYaml() gloo.Command[[]byte, []byte] {
	return patterns.Accumulate(func(lines [][]byte) ([][]byte, error) {
		return documents(yaml.NewDecoder(bytes.NewReader(text(lines))))
	})
}

// documents returns the JSON text of each document.
func documents(decoder *yaml.Decoder) ([][]byte, error) {
	var out [][]byte
	for {
		line, err := next(decoder)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, line)
	}
}

// text returns the text of lines, with a newline after each one. The last newline matters,
// because it can be part of a block of text.
func text(lines [][]byte) []byte {
	return bytes.Join(slices.Concat(lines, [][]byte{nil}), []byte{'\n'})
}

// next returns the JSON text of the next document, or io.EOF after the last one.
func next(decoder *yaml.Decoder) ([]byte, error) {
	var document yaml.Node
	if err := decoder.Decode(&document); errors.Is(err, io.EOF) {
		return nil, err
	} else if err != nil {
		return nil, ErrYAML.With(err)
	}
	asText(&document)
	var value any
	if err := document.Decode(&value); err != nil {
		return nil, ErrYAML.With(err)
	}
	return jsontext.Encode(value)
}

// asText makes each date and each key below node a string.
func asText(node *yaml.Node) {
	if node.ShortTag() == "!!timestamp" {
		node.Tag = "!!str"
	}
	for i, child := range node.Content {
		if node.Kind == yaml.MappingNode && i%2 == 0 {
			node.Content[i] = key(child)
		}
		asText(child)
	}
}

// key returns the string with the text of a key. A key that is not a scalar stays as it is,
// and so does the merge key.
func key(node *yaml.Node) *yaml.Node {
	scalar := node
	if node.Kind == yaml.AliasNode {
		scalar = node.Alias
	}
	if scalar.Kind != yaml.ScalarNode || scalar.ShortTag() == "!!merge" {
		return node
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: scalar.Value, Line: node.Line, Column: node.Column}
}
