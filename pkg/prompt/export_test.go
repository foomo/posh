package prompt

import (
	"context"

	"github.com/foomo/posh/pkg/prompt/editor"
)

// EditorStyles exposes the editor's colors.
func EditorStyles(p *Prompt) editor.Styles {
	return p.editorStyles()
}

// SetRunEditor replaces how Run drives an editor.
func SetRunEditor(p *Prompt, v func(ctx context.Context, inst *editor.Editor) error) {
	p.runEditor = v
}
