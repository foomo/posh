package prompt

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/prompt/goprompt"
)

type editorResult int

const (
	editorPending editorResult = iota
	editorLine
	editorInterrupt
	editorExit
	// editorClear asks Run to clear the screen and edit the line on.
	editorClear
)

const (
	// editorMaxRows is the height of the completion menu, as in go-prompt.
	editorMaxRows = 6
	// editorWordSeparators end the word a selected suggestion replaces. posh
	// configured go-prompt with the same file path separators.
	editorWordSeparators = " /"
	// historySearchMarker is shown before the query while searching history.
	historySearchMarker = "#"
)

type (
	// editor reads one line of input. It is a Bubble Tea model that keeps
	// go-prompt's flow:
	//
	//   - the menu shows the suggestions for the text before the cursor as
	//     you type, below the word they complete
	//   - Tab and Down select the next suggestion, Shift+Tab and Up the
	//     previous one, and the selection is previewed in the line
	//   - any other key first accepts the selection, then acts
	//   - with nothing selected, Up and Down go through the history
	//   - Ctrl+R searches the history, Ctrl+L clears the screen, Ctrl+C
	//     discards the line and Ctrl+D on an empty line exits
	editor struct {
		input    textinput.Model
		prefix   string
		title    string
		styles   editorStyles
		complete func(input string) []goprompt.Suggest
		// searchHistory returns the history matching a query, nil when
		// history search is disabled.
		searchHistory func(query string) []goprompt.Suggest

		suggests []goprompt.Suggest
		selected int
		scroll   int
		// completedFor is the input and cursor the suggestions are for.
		completedFor string

		history    []string
		historyPos int
		draft      string

		search bool

		width, height int
		result        editorResult
	}
	editorStyles struct {
		text         lipgloss.Style
		selectedText lipgloss.Style
		desc         lipgloss.Style
		selectedDesc lipgloss.Style
		thumb        lipgloss.Style
		track        lipgloss.Style
	}
)

func newEditor(prefix string, history []string, complete, searchHistory func(string) []goprompt.Suggest, styles editorStyles) *editor {
	input := textinput.New()
	input.Prompt = ""
	input.Focus()

	m := &editor{
		input:         input,
		prefix:        prefix,
		styles:        styles,
		complete:      complete,
		searchHistory: searchHistory,
		selected:      -1,
		history:       history,
		historyPos:    len(history),
		width:         80,
	}
	m.refresh()

	return m
}

func (m *editor) Init() tea.Cmd {
	return nil
}

func (m *editor) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.PasteMsg:
		m.accept()
	}

	var cmd tea.Cmd

	m.input, cmd = m.input.Update(msg)
	m.refresh()

	return m, cmd
}

// Line returns the line read.
func (m *editor) Line() string {
	return m.input.Value()
}

func (m *editor) View() tea.View {
	value, cursor := m.preview()

	marker := ""
	if m.search {
		marker = historySearchMarker
	}

	width := max(m.width, 1)
	head := ansi.StringWidth(m.prefix) + ansi.StringWidth(marker)
	beforeCursor := head + ansi.StringWidth(string(value[:cursor]))

	lines := strings.Split(ansi.Hardwrap(m.prefix+marker+string(value), width, true), "\n")
	cx, cy := beforeCursor%width, beforeCursor/width

	for len(lines) <= cy {
		lines = append(lines, "")
	}

	var view tea.View

	view.WindowTitle = m.title

	if m.result == editorClear {
		return view
	}

	if m.result != editorPending {
		// Bubble Tea erases the last row of the frame when it exits, so an
		// empty one keeps the line in the scrollback above the output.
		view.SetContent(strings.Join(lines, "\n") + "\n")
		return view
	}

	// The menu starts below the word it completes.
	wordX := head + ansi.StringWidth(string(value[:m.wordStartIn(value, cursor)]))
	if m.search {
		wordX = head
	}

	rows := len(lines)
	if m.height > 0 {
		rows = m.height - len(lines)
	}

	lines = append(lines, m.menu(wordX%width, width, rows)...)

	view.SetContent(strings.Join(lines, "\n"))
	view.Cursor = tea.NewCursor(cx, cy)

	return view
}

func (m *editor) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab":
		m.next()
		return m, nil
	case "shift+tab":
		m.prev()
		return m, nil
	case "down":
		if m.selected >= 0 {
			m.next()
		} else {
			m.newer()
		}

		return m, nil
	case "up":
		if m.selected >= 0 {
			m.prev()
		} else {
			m.older()
		}

		return m, nil
	case "ctrl+c":
		m.result = editorInterrupt
		return m, tea.Quit
	case "ctrl+l":
		// In inline mode Bubble Tea clears only its own frame.
		m.result = editorClear
		return m, tea.Quit
	case "ctrl+d":
		if m.input.Value() == "" && !m.search {
			m.result = editorExit
			return m, tea.Quit
		}
	case "ctrl+r":
		if m.searchHistory != nil && !m.search {
			m.accept()
			m.search = true
			m.refresh()

			return m, nil
		}
	case "enter":
		if m.search && m.selected < 0 {
			// Like bash's reverse-i-search: run the best match, or the
			// query as typed.
			if matches := m.searchHistory(m.input.Value()); len(matches) > 0 {
				m.input.SetValue(matches[0].Text)
			}

			m.search = false
		}

		m.accept()
		m.suggests = nil
		m.result = editorLine

		return m, tea.Quit
	case "backspace":
		// Backspace on an empty query leaves the search, as deleting the
		// marker did before.
		if m.search && m.selected < 0 && m.input.Value() == "" {
			m.search = false
			m.refresh()

			return m, nil
		}
	}

	m.accept()

	var cmd tea.Cmd

	m.input, cmd = m.input.Update(msg)
	m.refresh()

	return m, cmd
}

// refresh updates the suggestions when the input or the cursor has moved.
func (m *editor) refresh() {
	key := m.input.Value() + "\x00" + strconv.Itoa(m.input.Position())
	if m.search {
		key = "search\x00" + key
	}

	if key == m.completedFor {
		return
	}

	m.completedFor = key
	m.selected, m.scroll = -1, 0

	if m.search {
		m.suggests = m.searchHistory(m.input.Value())
		return
	}

	m.suggests = m.complete(string([]rune(m.input.Value())[:m.input.Position()]))
}

func (m *editor) next() {
	if len(m.suggests) == 0 {
		return
	}

	m.selected++
	if m.selected >= len(m.suggests) {
		m.selected, m.scroll = -1, 0
		return
	}

	if rows := m.menuRows(); m.selected >= m.scroll+rows {
		m.scroll = m.selected - rows + 1
	}
}

func (m *editor) prev() {
	if len(m.suggests) == 0 {
		return
	}

	m.selected--
	if m.selected < -1 {
		m.selected = len(m.suggests) - 1
		m.scroll = max(0, len(m.suggests)-m.menuRows())
	}

	if m.selected >= 0 && m.selected < m.scroll {
		m.scroll = m.selected
	}
}

// accept puts the selected suggestion into the line.
func (m *editor) accept() {
	if m.selected < 0 || m.selected >= len(m.suggests) {
		return
	}

	if m.search {
		m.input.SetValue(m.suggests[m.selected].Text)
		m.input.CursorEnd()
		m.search = false
	} else {
		value, cursor := m.preview()
		m.input.SetValue(string(value))
		m.input.SetCursor(cursor)
	}

	m.selected, m.scroll = -1, 0
	m.refresh()
}

// preview returns the line with the selected suggestion in place of the word
// before the cursor, and the cursor after it.
func (m *editor) preview() ([]rune, int) {
	value := []rune(m.input.Value())
	pos := m.input.Position()

	if m.selected < 0 || m.selected >= len(m.suggests) {
		return value, pos
	}

	text := []rune(m.suggests[m.selected].Text)
	if m.search {
		return text, len(text)
	}

	start := m.wordStart()
	line := make([]rune, 0, len(value)+len(text))
	line = append(line, value[:start]...)
	line = append(line, text...)
	line = append(line, value[pos:]...)

	return line, start + len(text)
}

func (m *editor) wordStart() int {
	return m.wordStartIn([]rune(m.input.Value()), m.input.Position())
}

func (m *editor) older() {
	if m.historyPos == 0 {
		return
	}

	if m.historyPos == len(m.history) {
		m.draft = m.input.Value()
	}

	m.historyPos--
	m.input.SetValue(m.history[m.historyPos])
	m.input.CursorEnd()
	m.refresh()
}

func (m *editor) newer() {
	if m.historyPos >= len(m.history) {
		return
	}

	m.historyPos++
	if m.historyPos == len(m.history) {
		m.input.SetValue(m.draft)
	} else {
		m.input.SetValue(m.history[m.historyPos])
	}

	m.input.CursorEnd()
	m.refresh()
}

// menuRows returns how many suggestions the menu shows.
func (m *editor) menuRows() int {
	return min(editorMaxRows, len(m.suggests))
}

func (m *editor) wordStartIn(value []rune, cursor int) int {
	for i := cursor - 1; i >= 0; i-- {
		if strings.ContainsRune(editorWordSeparators, value[i]) {
			return i + 1
		}
	}

	return 0
}

// menu renders the visible suggestions, at most maxRows of them, as go-prompt
// did: the text and description columns and a scrollbar, starting at column x.
func (m *editor) menu(x, width, maxRows int) []string {
	rows := min(m.menuRows(), maxRows)
	if rows <= 0 {
		return nil
	}

	textWidth, descWidth := 0, 0
	for _, s := range m.suggests {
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
	if n := len(m.suggests); n > rows {
		size := max(1, rows*rows/n)
		thumbStart = m.scroll * rows / n
		thumbEnd = min(rows, thumbStart+size)
	}

	out := make([]string, 0, rows)

	for i := range rows {
		s := m.suggests[m.scroll+i]
		text, desc := m.styles.text, m.styles.desc

		if m.scroll+i == m.selected {
			text, desc = m.styles.selectedText, m.styles.selectedDesc
		}

		row := strings.Repeat(" ", x) + text.Render(cell(s.Text, textWidth))
		if descWidth > 0 {
			row += desc.Render(cell(s.Description, descWidth))
		}

		if i >= thumbStart && i < thumbEnd {
			row += m.styles.thumb.Render(" ")
		} else {
			row += m.styles.track.Render(" ")
		}

		out = append(out, row)
	}

	return out
}

// cell pads s with a space on each side to width, truncating it if needed.
func cell(s string, width int) string {
	s = ansi.Truncate(" "+s, width-1, "…")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}
