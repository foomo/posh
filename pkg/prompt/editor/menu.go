package editor

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/prompt/suggest"
	"github.com/pkg/errors"
)

type (
	// Menu is a dropdown of suggestions with a selection, drawn as a
	// text and a description column and a scrollbar.
	// Next past the last suggestion, or Prev before the first, selects none.
	Menu struct {
		maxRows  int
		styles   MenuStyles
		items    []suggest.Suggest
		selected int
		scroll   int
	}
	MenuOption func(*Menu) error
)

// Widest text and description columns, padding included, so a long
// suggestion or history line does not stretch the menu across the window.
const (
	menuMaxTextWidth = 50
	menuMaxDescWidth = 60
	menuMinDescWidth = 20
)

// ------------------------------------------------------------------------------------------------
// ~ Options
// ------------------------------------------------------------------------------------------------

// MenuWithMaxRows sets the most suggestions shown at once.
func MenuWithMaxRows(v int) MenuOption {
	return func(o *Menu) error {
		if v < 1 {
			return errors.Errorf("invalid menu max rows %d", v)
		}

		o.maxRows = v

		return nil
	}
}

func MenuWithStyles(v MenuStyles) MenuOption {
	return func(o *Menu) error {
		o.styles = v
		return nil
	}
}

// ------------------------------------------------------------------------------------------------
// ~ Constructor
// ------------------------------------------------------------------------------------------------

// NewMenu returns an empty menu.
func NewMenu(opts ...MenuOption) (*Menu, error) {
	inst := &Menu{
		maxRows:  6,
		styles:   DefaultStyles().Menu,
		selected: -1,
	}

	for _, opt := range opts {
		if opt != nil {
			if err := opt(inst); err != nil {
				return nil, err
			}
		}
	}

	return inst, nil
}

// ------------------------------------------------------------------------------------------------
// ~ Getter
// ------------------------------------------------------------------------------------------------

// Items returns the suggestions.
func (m *Menu) Items() []suggest.Suggest {
	return m.items
}

// Selected returns the selected suggestion.
func (m *Menu) Selected() (suggest.Suggest, bool) {
	if m.selected < 0 || m.selected >= len(m.items) {
		return suggest.Suggest{}, false
	}

	return m.items[m.selected], true
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

// SetItems replaces the suggestions and clears the selection.
func (m *Menu) SetItems(items []suggest.Suggest) {
	m.items = items
	m.Reset()
}

// Reset clears the selection.
func (m *Menu) Reset() {
	m.selected, m.scroll = -1, 0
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
		textWidth = max(textWidth, ansi.StringWidth(oneLine(s.Text))+2)
		if s.Description != "" {
			descWidth = max(descWidth, ansi.StringWidth(oneLine(s.Description))+2)
		}
	}

	textWidth, descWidth = min(textWidth, menuMaxTextWidth), min(descWidth, menuMaxDescWidth)

	// Stay anchored at x: shrink the descriptions to fit right of it, down to
	// menuMinDescWidth, before shifting the menu left. Shifting on every
	// keystroke makes the menu jump as the suggestions change.
	if over := x + textWidth + descWidth + 1 - width; over > 0 {
		descWidth -= min(over, max(0, descWidth-menuMinDescWidth))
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

// ------------------------------------------------------------------------------------------------
// ~ Private methods
// ------------------------------------------------------------------------------------------------

func (m *Menu) rows() int {
	return min(m.maxRows, len(m.items))
}

// cell pads s with a space on each side to width, truncating it if needed.
func cell(s string, width int) string {
	s = ansi.Truncate(" "+oneLine(s), width-1, "…")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}

// oneLine collapses s's whitespace, line breaks included, to single spaces so
// it renders on one row.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
