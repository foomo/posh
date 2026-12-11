package git

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/foomo/posh/pkg/util/files"
)

// Find returns the files below dir whose base name matches pattern (filepath.Match syntax).
// Paths are prefixed with dir, like github.com/foomo/posh/pkg/util/files.Find, and sorted.
//
// Files ignored by git (.gitignore, .git/info/exclude, the global excludes file) are skipped;
// untracked files that are not ignored are included. Outside a git work tree, or without git,
// it falls back to walking dir, skipping dot directories and node_modules.
func Find(ctx context.Context, dir, pattern string) ([]string, error) {
	if _, err := filepath.Match(pattern, ""); err != nil {
		return nil, err
	}

	out, err := exec.CommandContext(ctx, "git", "-C", dir,
		"ls-files", "-z", "--cached", "--others", "--exclude-standard", "--deduplicate",
		"--", ":(glob)**/"+pattern,
	).Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return files.Find(ctx, dir, pattern, files.FindWithIsFile(true), files.FindWithIgnore(`^(node_modules|\.\w*)$`))
	}

	var ret []string

	for name := range bytes.SplitSeq(out, []byte{0}) {
		if len(name) == 0 {
			continue
		}

		p := join(dir, string(name))
		// tracked files deleted without `git rm` are still listed
		if _, err := os.Stat(p); err == nil {
			ret = append(ret, p)
		}
	}

	slices.Sort(ret)

	return slices.Compact(ret), nil
}

// join prefixes name with dir the way fastwalk does, so results match files.Find.
func join(dir, name string) string {
	if dir == "" || os.IsPathSeparator(dir[len(dir)-1]) {
		return dir + name
	}

	return dir + string(os.PathSeparator) + name
}
