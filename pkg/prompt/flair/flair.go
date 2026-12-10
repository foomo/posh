package flair

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	gradientFrom = lipgloss.Color("#00d7ff")
	gradientTo   = lipgloss.Color("#d75fff")
	styleHint    = lipgloss.NewStyle().Faint(true)
)

func DefaultFlair(title string) error {
	rows := renderBig(title)

	var width int
	if len(rows) > 0 {
		width = len([]rune(rows[0]))
	}

	// one gradient step per column, so every glyph shades left to right
	colors := lipgloss.Blend1D(max(width, 2), gradientFrom, gradientTo)

	var out strings.Builder

	out.WriteString("\n")

	for _, row := range rows {
		for x, r := range []rune(row) {
			if r == ' ' {
				out.WriteRune(r)
			} else {
				out.WriteString(lipgloss.NewStyle().Foreground(colors[x]).Render(string(r)))
			}
		}

		out.WriteString("\n")
	}

	out.WriteString("\n" + styleHint.Render("Use `exit` or `Ctrl-D` to exit this program.") + "\n")

	_, err := lipgloss.Println(out.String())

	return err
}
