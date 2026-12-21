package prompt_test

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/foomo/posh/pkg/command"
	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt"
	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/foomo/posh/pkg/readline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type probe struct {
	executed int
	shutdown int
	ctxErr   error
}

func (p *probe) Name() string        { return "probe" }
func (p *probe) Description() string { return "probe" }

func (p *probe) Execute(context.Context, *readline.Readline) error {
	p.executed++
	return nil
}

func (p *probe) Shutdown(ctx context.Context) error {
	p.shutdown++
	p.ctxErr = ctx.Err()

	return nil
}

var _ command.Shutdowner = (*probe)(nil)

func key(code rune, mod tea.KeyMod) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: mod} }

// typeLine feeds keys to the editor as a terminal would.
func typeLine(inst *editor.Editor, text string, last tea.KeyPressMsg) {
	for _, r := range text {
		_, _ = inst.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}

	_, _ = inst.Update(last)
}

// TestRun_Flow pins what each way of ending a line does: Ctrl+L keeps the
// line, Ctrl+C drops it, Enter runs it and Ctrl+D exits, always shutting down.
func TestRun_Flow(t *testing.T) {
	t.Parallel()

	cmd := &probe{}

	inst, err := prompt.New(log.NewFmt(), prompt.WithCommands(command.Commands{"probe": cmd}))
	require.NoError(t, err)

	steps := []func(e *editor.Editor){
		func(e *editor.Editor) { typeLine(e, "probe", key('l', tea.ModCtrl)) }, // cleared
		func(e *editor.Editor) { _, _ = e.Update(key(tea.KeyEnter, 0)) },       // same line runs
		func(e *editor.Editor) { typeLine(e, "probe", key('c', tea.ModCtrl)) }, // discarded
		func(e *editor.Editor) { _, _ = e.Update(key('d', tea.ModCtrl)) },      // exit
	}

	prompt.SetRunEditor(inst, func(_ context.Context, e *editor.Editor) error {
		steps[0](e)
		steps = steps[1:]

		return nil
	})

	require.NoError(t, inst.Run())
	assert.Equal(t, 1, cmd.executed)
	assert.Equal(t, 1, cmd.shutdown)
	assert.Empty(t, steps)
}

// TestRun_EditorError pins that a failing editor, such as a cancelled context,
// still shuts the commands down, with a context that is not cancelled.
func TestRun_EditorError(t *testing.T) {
	t.Parallel()

	cmd := &probe{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	inst, err := prompt.New(log.NewFmt(), prompt.WithContext(ctx), prompt.WithCommands(command.Commands{"probe": cmd}))
	require.NoError(t, err)

	boom := errors.New("boom")

	prompt.SetRunEditor(inst, func(context.Context, *editor.Editor) error { return boom })

	require.ErrorIs(t, inst.Run(), boom)
	assert.Equal(t, 1, cmd.shutdown)
	assert.NoError(t, cmd.ctxErr)
}
