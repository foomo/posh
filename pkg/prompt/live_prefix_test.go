package prompt_test

import (
	"testing"

	"github.com/foomo/posh/pkg/env"
	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLivePrefixOncePerLine pins that the git prefix is read once per line:
// go-prompt asks for it several times on every key, and reading the refs of a
// large repo each time made typing lag. A line run in between may switch the
// branch, so the next prompt reads it again.
func TestLivePrefixOncePerLine(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	require.NoError(t, err)
	wt, err := repo.Worktree()
	require.NoError(t, err)
	_, err = wt.Commit("init", &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{Name: "t", Email: "t@t"}})
	require.NoError(t, err)

	t.Setenv("PROJECT_ROOT", "")
	require.NoError(t, env.SetProjectRoot(dir))

	subject, err := prompt.New(log.NewFmt(), prompt.WithPrefix("posh"), prompt.WithPrefixGit(true))
	require.NoError(t, err)

	prefix, ok := prompt.LivePrefix(subject)
	require.True(t, ok)
	assert.Equal(t, "posh (master) › ", prefix)

	require.NoError(t, wt.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName("other"), Create: true}))

	prefix, _ = prompt.LivePrefix(subject)
	assert.Equal(t, "posh (master) › ", prefix, "the prefix must not be read again while editing a line")

	prompt.ExecuteLine(subject, "")

	prefix, _ = prompt.LivePrefix(subject)
	assert.Equal(t, "posh (other) › ", prefix)
}
