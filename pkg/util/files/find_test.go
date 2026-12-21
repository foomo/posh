package files_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/foomo/posh/pkg/util/files"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for i := range 50 {
		dir := filepath.Join(root, "d"+strconv.Itoa(i))
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "x.txt"), nil, 0o600))
	}

	ret, err := files.Find(t.Context(), root, "*.txt", files.FindWithIsFile(true))
	require.NoError(t, err)
	assert.Len(t, ret, 50)
}
