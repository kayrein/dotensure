package internal

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCoverage_Basic(t *testing.T) {
	coverage := Coverage{
		Expected: map[Query]struct{}{
			Query{Tag: "foo", Query: "a"}: {},
			Query{Tag: "bar", Query: "b"}: {},
			Query{Query: "a"}:             {},
			Query{Query: "c"}:             {},
			Query{Tag: "bar", Query: "d"}: {},
		},
		Executed: map[Query][]string{
			Query{Query: "a"}:             {""},
			Query{Tag: "bar", Query: "a"}: {""},
		},
	}

	var buffer bytes.Buffer
	found, expected, err := coverage.FindDiffs(false, nil, &buffer)
	require.NoError(t, err)

	assert.Equal(t, 1, found)
	assert.Equal(t, 5, expected)

	expectedBuffer := `Expected query not executed: bar.b
Expected query not executed: bar.d
Expected query not executed: c
Expected query not executed: foo.a

: 1
bar: 2
foo: 1

`
	assert.Equal(t, expectedBuffer, buffer.String())
}

func TestCoverage_IgnoreList(t *testing.T) {
	coverage := Coverage{
		Expected: map[Query]struct{}{
			Query{Tag: "foo", Query: "a"}: {},
			Query{Tag: "bar", Query: "b"}: {},
			Query{Query: "a"}:             {},
			Query{Query: "c"}:             {},
			Query{Tag: "bar", Query: "d"}: {},
			Query{Tag: "bar", Query: "e"}: {},
		},
		Executed: map[Query][]string{
			Query{Query: "a"}:             {""},
			Query{Tag: "bar", Query: "a"}: {""},
		},
	}

	var buffer bytes.Buffer
	found, expected, err := coverage.FindDiffs(false, map[string]struct{}{"b": {}, "d": {}}, &buffer)
	require.NoError(t, err)

	assert.Equal(t, 1, found)
	assert.Equal(t, 4, expected)

	expectedBuffer := `Expected query not executed: bar.e
Expected query not executed: c
Expected query not executed: foo.a

: 1
bar: 1
foo: 1

`
	assert.Equal(t, expectedBuffer, buffer.String())
}
