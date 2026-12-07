package tuplefile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FuzzParseTuples checks that tuple file contents are parsed or rejected without panicking.
func FuzzParseTuples(f *testing.F) {
	seeds, err := filepath.Glob(filepath.Join("..", "..", "cmd", "tuple", "testdata", "tuples*"))
	require.NoError(f, err)
	require.NotEmpty(f, seeds)

	for _, seed := range seeds {
		data, err := os.ReadFile(seed)
		require.NoError(f, err)
		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, fileName := range []string{"tuples.json", "tuples.jsonl", "tuples.yaml"} {
			tuples, err := ParseTuples(fileName, data)
			if err == nil {
				assert.NotEmpty(t, tuples, fileName)
			}
		}

		// A csv file with only a header row parses to no tuples.
		_, _ = ParseTuples("tuples.csv", data)
	})
}
