package main_test

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/kayrein/dotensure/internal/pipe"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func jsonToStream(entries []pipe.JsonLogItem) (io.Reader, error) {
	sb := strings.Builder{}
	for _, entry := range entries {
		line, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		sb.Write(line)
		sb.WriteString("\n")
	}
	return strings.NewReader(sb.String()), nil
}

func TestParser_BasicCase(t *testing.T) {
	var input = []pipe.JsonLogItem{
		{Action: pipe.Output, Output: "ExpectedQuery: a; foo"},
		{Action: pipe.Output, Output: "something else"},
		{Action: pipe.Output, Output: "ExpectedQuery: b; bar"},
		{Action: pipe.Output, Output: "ExpectedQuery: a"},
		{Action: pipe.Output, Output: "ExpectedQuery: c\\n"},
		{Action: pipe.Output, Output: "ExpectedQuery: d; bar"},
		{Action: pipe.Fail, Output: "test failed"},
		{Action: pipe.Output, Output: "ExecutedQuery: a"},
		{Action: pipe.Output, Output: "ExecutedQuery: a; bar\\n"},
	}
	text, err := jsonToStream(input)
	require.NoError(t, err)
	var buffer bytes.Buffer
	parser := pipe.NewParser(text)
	results, err := parser.Parse()
	require.NoError(t, err)
	numFound, numExpected, err := results.FindDiffs(false, nil, &buffer)
	assert.Equal(t, 1, numFound)
	assert.Equal(t, 5, numExpected)

	output := `Expected query not executed: bar.b
Expected query not executed: bar.d
Expected query not executed: c
Expected query not executed: foo.a

: 1
bar: 2
foo: 1

`
	assert.Equal(t, output, buffer.String())
}

func TestParser_IgnoreList(t *testing.T) {
	var input = []pipe.JsonLogItem{
		{Action: pipe.Output, Output: "ExpectedQuery: a; foo"},
		{Action: pipe.Output, Output: "something else"},
		{Action: pipe.Output, Output: "ExpectedQuery: b; bar"},
		{Action: pipe.Output, Output: "ExpectedQuery: a"},
		{Action: pipe.Output, Output: "ExpectedQuery: c\\n"},
		{Action: pipe.Output, Output: "ExpectedQuery: d; bar"},
		{Action: pipe.Output, Output: "ExpectedQuery: e; bar"},
		{Action: pipe.Fail, Output: "test failed"},
		{Action: pipe.Output, Output: "ExecutedQuery: a"},
		{Action: pipe.Output, Output: "ExecutedQuery: a; bar\\n"},
	}
	text, err := jsonToStream(input)
	require.NoError(t, err)
	var buffer bytes.Buffer

	parser := pipe.NewParser(text)
	results, err := parser.Parse()
	require.NoError(t, err)
	numFound, numExpected, err := results.FindDiffs(false, map[string]struct{}{"b": {}, "d": {}}, &buffer)
	require.NoError(t, err)
	assert.Equal(t, 1, numFound)
	assert.Equal(t, 4, numExpected)

	output := `Expected query not executed: bar.e
Expected query not executed: c
Expected query not executed: foo.a

: 1
bar: 1
foo: 1

`
	assert.Equal(t, output, buffer.String())
}
