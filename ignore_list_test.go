package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadIgnoreList(t *testing.T) {
	content := `a
d

f`
	dir := t.TempDir()

	path := filepath.Join(dir, "ignore-test.txt")
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	ignoreList, err := readIgnoreList(&path)
	require.NoError(t, err)

	assert.Equal(t, IgnoreList{"a": {}, "d": {}, "f": {}}, ignoreList)

	assert.True(t, ignoreList.Contains("a", "b"))
	assert.True(t, ignoreList.Contains("a"))
	assert.False(t, ignoreList.Contains("b"))
	assert.True(t, ignoreList.Contains("c", "d"))
	assert.False(t, ignoreList.Contains("b", "c", "z"))
	assert.False(t, ignoreList.Contains("g", "h", "i", "j", "k"))
	assert.True(t, ignoreList.Contains("g", "h", "i", "j", "k", "a"))
	assert.False(t, ignoreList.Contains())
	assert.False(t, ignoreList.Contains(""))
}
