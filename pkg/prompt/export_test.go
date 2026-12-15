package prompt

import (
	"github.com/foomo/posh/pkg/prompt/editor"
)

// EditorStyles exposes the editor's colors.
func EditorStyles(p *Prompt) editor.Styles {
	return p.editorStyles()
}
