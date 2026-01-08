package pipe

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/kayrein/dotensure/internal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func jsonToStream(entries []JsonLogItem) (io.Reader, error) {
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
	var input = []JsonLogItem{
		{Action: Output, Output: "ExpectedQuery: a; foo"},
		{Action: Output, Output: "something else"},
		{Action: Output, Output: "ExpectedQuery: b; bar"},
		{Action: Output, Output: "ExpectedQuery: a"},
		{Action: Output, Output: "ExpectedQuery: c\\n"},
		{Action: Output, Output: "ExpectedQuery: d; bar"},
		{Action: Fail, Output: "test failed"},
		{Action: Output, Output: "ExecutedQuery: a"},
		{Action: Output, Output: "ExecutedQuery: a; bar\\n"},
	}
	text, err := jsonToStream(input)
	require.NoError(t, err)
	p := NewParser(text)
	results, err := p.Parse()
	require.NoError(t, err)

	if assert.Len(t, results.Expected, 5) {
		assert.Contains(t, results.Expected, internal.Query{Tag: "foo", Query: "a"})
		assert.Contains(t, results.Expected, internal.Query{Tag: "bar", Query: "b"})
		assert.Contains(t, results.Expected, internal.Query{Query: "a"})
		assert.Contains(t, results.Expected, internal.Query{Query: "c"})
		assert.Contains(t, results.Expected, internal.Query{Tag: "bar", Query: "d"})
	}

	if assert.Len(t, results.Executed, 2) {
		assert.Contains(t, results.Executed, internal.Query{Query: "a"})
		assert.Contains(t, results.Executed, internal.Query{Tag: "bar", Query: "a"})
	}
}
