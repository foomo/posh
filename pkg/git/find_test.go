package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/foomo/posh-providers/pkg/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func write(t *testing.T, dir string, names ...string) {
	t.Helper()

	for _, name := range names {
		p := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(name), 0o600))
	}
}

func run(t *testing.T, dir string, args ...string) {
	t.Helper()

	out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	require.NoError(t, err, string(out))
}

func TestFind(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, "init", "-q")
	write(t, dir, ".gitignore", "go.mod", "a/go.mod", "c/go.mod", "a/other.txt")
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("dist/\n"), 0o600))
	run(t, dir, "add", ".")
	write(t, dir, "b/go.mod", "dist/go.mod")
	require.NoError(t, os.Remove(filepath.Join(dir, "c/go.mod")))

	got, err := git.Find(t.Context(), dir, "go.mod")
	require.NoError(t, err)
	assert.Equal(t, []string{dir + "/a/go.mod", dir + "/b/go.mod", dir + "/go.mod"}, got)
}

func TestFind_fallback(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a/go.mod", "node_modules/x/go.mod", ".hidden/go.mod")

	got, err := git.Find(t.Context(), dir, "go.mod")
	require.NoError(t, err)
	assert.Equal(t, []string{dir + "/a/go.mod"}, got)
}
