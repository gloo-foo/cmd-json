package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/gomatic/cirql"
)

// QueryScript is the source text of a cirql query: stages separated by "|".
type QueryScript string

// Query runs a cirql query over the values of a JSON text. See github.com/gomatic/cirql.
//
//		filter .stars > 1000 | map { name: .name } | sort .name | limit 10
//
//	  - Q1: The input is read as [Decode] reads it. The query gets all values as one list,
//	    which is empty for an empty input.
//	  - Q2: Each result is one line, in the form of [Process].
//	  - Q3: A number that the query only reads or compares is exact and keeps its text. A
//	    calculation is exact if int64 has the operands and the result, else it is a float64.
//	  - Q4: A wrong query fails with ErrQuery, and the run reads no input. A query whose
//	    run fails has the same error and no lines.
func Query(script QueryScript) gloo.Command[[]byte, []byte] {
	pipeline, err := cirql.Parse(cirql.Query(script))
	if err != nil {
		return patterns.Fail[[]byte](ErrQuery.With(err))
	}
	return patterns.Accumulate(func(lines [][]byte) ([][]byte, error) {
		return query(pipeline, bytes.Join(lines, newline))
	})
}

// query runs the pipeline over the values of text.
func query(pipeline cirql.Pipeline, text []byte) ([][]byte, error) {
	values, err := decode(text)
	if err != nil {
		return nil, err
	}
	results, err := pipeline.Run(elements(values))
	if err != nil {
		return nil, ErrQuery.With(err)
	}
	return encode(results)
}
