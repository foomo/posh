package editor

import (
	"charm.land/lipgloss/v2"
)

type (
	// Styles color the editor.
	Styles struct {
		Menu        MenuStyles
		SearchLabel lipgloss.Style
	}
	// MenuStyles color the menu's columns and scrollbar.
	MenuStyles struct {
		Text                lipgloss.Style
		SelectedText        lipgloss.Style
		Description         lipgloss.Style
		SelectedDescription lipgloss.Style
		Thumb               lipgloss.Style
		Track               lipgloss.Style
	}
)

// DefaultStyles returns the colors used without a theme.
func DefaultStyles() Styles {
	white, black := lipgloss.Color("15"), lipgloss.Color("0")
	cyan, turquoise := lipgloss.Color("6"), lipgloss.Color("14")

	return Styles{
		Menu: MenuStyles{
			Text:                lipgloss.NewStyle().Foreground(white).Background(cyan),
			SelectedText:        lipgloss.NewStyle().Foreground(black).Background(turquoise).Bold(true),
			Description:         lipgloss.NewStyle().Foreground(black).Background(turquoise),
			SelectedDescription: lipgloss.NewStyle().Foreground(white).Background(cyan),
			Thumb:               lipgloss.NewStyle().Background(lipgloss.Color("8")),
			Track:               lipgloss.NewStyle().Background(cyan),
		},
		SearchLabel: lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
	}
}
