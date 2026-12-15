package editor

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type (
	// Menu is a dropdown of suggestions with a selection, drawn as go-prompt
	// drew its completions: a text and a description column and a scrollbar.
	// Next past the last suggestion, or Prev before the first, selects none.
	Menu struct {
		maxRows  int
		styles   MenuStyles
		items    []Suggest
		selected int
		scroll   int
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

// NewMenu returns an empty menu showing at most maxRows suggestions.
func NewMenu(maxRows int, styles MenuStyles) Menu {
	return Menu{maxRows: maxRows, styles: styles, selected: -1}
}

// SetItems replaces the suggestions and clears the selection.
func (m *Menu) SetItems(items []Suggest) {
	m.items = items
	m.Reset()
}

// Items returns the suggestions.
func (m *Menu) Items() []Suggest {
	return m.items
}

// Reset clears the selection.
func (m *Menu) Reset() {
	m.selected, m.scroll = -1, 0
}

// Selected returns the selected suggestion.
func (m *Menu) Selected() (Suggest, bool) {
	if m.selected < 0 || m.selected >= len(m.items) {
		return Suggest{}, false
	}

	return m.items[m.selected], true
}

// Next selects the next suggestion, the first if none is selected.
func (m *Menu) Next() {
	if len(m.items) == 0 {
		return
	}

	m.selected++
	if m.selected >= len(m.items) {
		m.Reset()
		return
	}

	if rows := m.rows(); m.selected >= m.scroll+rows {
		m.scroll = m.selected - rows + 1
	}
}

// Prev selects the previous suggestion, the last if none is selected.
func (m *Menu) Prev() {
	if len(m.items) == 0 {
		return
	}

	m.selected--
	if m.selected < -1 {
		m.selected = len(m.items) - 1
		m.scroll = max(0, len(m.items)-m.rows())
	}

	if m.selected >= 0 && m.selected < m.scroll {
		m.scroll = m.selected
	}
}

// Render returns the visible rows, at most maxRows of them, starting at
// column x and fitted to width.
func (m *Menu) Render(x, width, maxRows int) []string {
	rows := min(m.rows(), maxRows)
	if rows <= 0 {
		return nil
	}

	textWidth, descWidth := 0, 0
	for _, s := range m.items {
		textWidth = max(textWidth, ansi.StringWidth(s.Text)+2)
		if s.Description != "" {
			descWidth = max(descWidth, ansi.StringWidth(s.Description)+2)
		}
	}

	// Shrink the descriptions, then the texts, to fit the window.
	if over := textWidth + descWidth + 1 - width; over > 0 {
		cut := min(over, descWidth)
		descWidth -= cut
		textWidth = max(1, textWidth-(over-cut))
	}

	x = max(0, min(x, width-(textWidth+descWidth+1)))

	thumbStart, thumbEnd := 0, rows
	if n := len(m.items); n > rows {
		size := max(1, rows*rows/n)
		thumbStart = m.scroll * rows / n
		thumbEnd = min(rows, thumbStart+size)
	}

	out := make([]string, 0, rows)

	for i := range rows {
		s := m.items[m.scroll+i]
		text, desc := m.styles.Text, m.styles.Description

		if m.scroll+i == m.selected {
			text, desc = m.styles.SelectedText, m.styles.SelectedDescription
		}

		row := strings.Repeat(" ", x) + text.Render(cell(s.Text, textWidth))
		if descWidth > 0 {
			row += desc.Render(cell(s.Description, descWidth))
		}

		if i >= thumbStart && i < thumbEnd {
			row += m.styles.Thumb.Render(" ")
		} else {
			row += m.styles.Track.Render(" ")
		}

		out = append(out, row)
	}

	return out
}

func (m *Menu) rows() int {
	return min(m.maxRows, len(m.items))
}

// cell pads s with a space on each side to width, truncating it if needed.
func cell(s string, width int) string {
	s = ansi.Truncate(" "+s, width-1, "…")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}
