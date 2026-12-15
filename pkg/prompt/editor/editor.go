// Package editor is the line editor of posh's interactive prompt: a Bubble Tea
// model that reads one line, built from reusable parts.
//
//   - [Menu] is the dropdown of suggestions with a selection.
//   - [History] steps through past lines.
//   - A [Source] fills the menu for a mode of the editor and decides how a
//     chosen suggestion changes the line: [Words] completes the word before
//     the cursor, [Lines] offers whole lines for a history search.
//
// The editor keeps go-prompt's flow: the menu shows as you type, Tab and Down
// select the next suggestion and Shift+Tab and Up the previous one, previewed
// in the line, and any other key accepts the selection first. With nothing
// selected, Up and Down go through the history. Ctrl+R searches the history
// and Esc cancels the search, Ctrl+L clears the screen, Ctrl+C discards the
// line and Ctrl+D on an empty line exits.
package editor

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// SearchLabel is shown before the query while searching the history.
const SearchLabel = "history: "

type (
	// Editor reads one line. Run it with tea.NewProgram, then read Result
	// and Line.
	Editor struct {
		input    textinput.Model
		menu     *Menu
		maxRows  int
		history  *History
		complete Source
		search   Source
		prefix   string
		title    string
		styles   Styles
		result   Result
		width    int
		height   int
		// searching - Ctrl+R mode, the line is the query
		searching bool
		// beforeSearch - the line Ctrl+R was pressed on, restored on Esc
		beforeSearch string
		// suggestedFor - the mode, line and cursor the menu was filled for
		suggestedFor string
	}
	Option func(*Editor) error
)

// ------------------------------------------------------------------------------------------------
// ~ Options
// ------------------------------------------------------------------------------------------------

// WithPrefix sets the prompt before the line, styled.
func WithPrefix(v string) Option {
	return func(o *Editor) error {
		o.prefix = v
		return nil
	}
}

// WithTitle sets the terminal window title.
func WithTitle(v string) Option {
	return func(o *Editor) error {
		o.title = v
		return nil
	}
}

// WithHistory sets the history stepped through with Up and Down. Share one
// across editors: an entered line is added to it.
func WithHistory(v *History) Option {
	return func(o *Editor) error {
		o.history = v
		return nil
	}
}

// WithComplete sets the source filling the menu while typing.
func WithComplete(v Source) Option {
	return func(o *Editor) error {
		o.complete = v
		return nil
	}
}

// WithSearch sets the source filling the menu while searching the history.
// Without it Ctrl+R is unbound.
func WithSearch(v Source) Option {
	return func(o *Editor) error {
		o.search = v
		return nil
	}
}

// WithMaxRows sets the height of the menu.
func WithMaxRows(v int) Option {
	return func(o *Editor) error {
		o.maxRows = v
		return nil
	}
}

func WithStyles(v Styles) Option {
	return func(o *Editor) error {
		o.styles = v
		return nil
	}
}

// ------------------------------------------------------------------------------------------------
// ~ Constructor
// ------------------------------------------------------------------------------------------------

// New returns an editor reading an empty line.
func New(opts ...Option) (*Editor, error) {
	inst := &Editor{
		maxRows:  6,
		history:  NewHistory(nil),
		complete: Words{Complete: nil, Separators: " "},
		styles:   DefaultStyles(),
		width:    80,
	}

	for _, opt := range opts {
		if opt != nil {
			if err := opt(inst); err != nil {
				return nil, err
			}
		}
	}

	if value, err := NewMenu(MenuWithMaxRows(inst.maxRows), MenuWithStyles(inst.styles.Menu)); err != nil {
		return nil, err
	} else {
		inst.menu = value
	}

	inst.input = textinput.New()
	inst.input.Prompt = ""
	inst.input.Focus()

	inst.history.Rewind()
	inst.refresh()

	return inst, nil
}

// ------------------------------------------------------------------------------------------------
// ~ Getter
// ------------------------------------------------------------------------------------------------

// Line returns the line in the editor.
func (e *Editor) Line() string {
	return e.input.Value()
}

// Result returns how the editor finished, Pending while it reads.
func (e *Editor) Result() Result {
	return e.result
}

// Searching reports whether the editor searches the history.
func (e *Editor) Searching() bool {
	return e.searching
}

func (e *Editor) Menu() *Menu {
	return e.menu
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

func (e *Editor) Init() tea.Cmd {
	return nil
}

func (e *Editor) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		e.width, e.height = msg.Width, msg.Height
		return e, nil
	case tea.KeyPressMsg:
		return e.key(msg)
	case tea.PasteMsg:
		e.accept()
	}

	return e, e.edit(msg)
}

func (e *Editor) View() tea.View {
	line, cursor := e.preview()

	label := ""
	if e.searching {
		label = e.styles.SearchLabel.Render(SearchLabel)
	}

	width := max(e.width, 1)
	head := ansi.StringWidth(e.prefix) + ansi.StringWidth(label)
	beforeCursor := head + ansi.StringWidth(string(line[:cursor]))

	lines := strings.Split(ansi.Hardwrap(e.prefix+label+string(line), width, true), "\n")
	cx, cy := beforeCursor%width, beforeCursor/width

	for len(lines) <= cy {
		lines = append(lines, "")
	}

	var view tea.View

	view.WindowTitle = e.title

	switch e.result {
	case Pending:
	case Cleared:
		return view
	default:
		// Bubble Tea erases the last row of the frame when it exits, so an
		// empty one keeps the line in the scrollback above the output.
		view.SetContent(strings.Join(lines, "\n") + "\n")
		return view
	}

	// The menu starts below the word it completes.
	value, pos := e.value()
	menuX := head + ansi.StringWidth(string(value[:e.source().Anchor(value, pos)]))

	rows := e.maxRows
	if e.height > 0 {
		rows = e.height - len(lines)
	}

	lines = append(lines, e.menu.Render(menuX%width, width, rows)...)

	view.SetContent(strings.Join(lines, "\n"))
	view.Cursor = tea.NewCursor(cx, cy)

	return view
}

// Resume lets a Cleared editor be run again, keeping its line.
func (e *Editor) Resume() {
	e.result = Pending
}

// Preview returns the line as shown, with the selection in place, and the
// cursor in it.
func (e *Editor) Preview() (string, int) {
	line, cursor := e.preview()
	return string(line), cursor
}

// ------------------------------------------------------------------------------------------------
// ~ Private methods
// ------------------------------------------------------------------------------------------------

func (e *Editor) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	_, selected := e.menu.Selected()

	switch msg.String() {
	case "tab":
		e.menu.Next()
		return e, nil
	case "shift+tab":
		e.menu.Prev()
		return e, nil
	case "down":
		// While searching, the arrows always move in the results.
		if selected || e.searching {
			e.menu.Next()
		} else if line, ok := e.history.Newer(); ok {
			e.setLine(line)
		}

		return e, nil
	case "up":
		if selected || e.searching {
			e.menu.Prev()
		} else if line, ok := e.history.Older(e.input.Value()); ok {
			e.setLine(line)
		}

		return e, nil
	case "ctrl+c":
		return e.finish(Interrupted)
	case "ctrl+l":
		return e.finish(Cleared)
	case "ctrl+d":
		if e.input.Value() == "" && !e.searching {
			return e.finish(Exited)
		}
	case "ctrl+r":
		if e.search != nil && !e.searching {
			e.accept()
			e.beforeSearch = e.input.Value()
			e.searching = true
			e.refresh()

			return e, nil
		}
	case "esc":
		// Esc leaves the search with the selection, or cancels it.
		if e.searching {
			if selected {
				e.accept()
			} else {
				e.searching = false
				e.setLine(e.beforeSearch)
			}

			return e, nil
		}
	case "enter":
		// Like bash's reverse-i-search, Enter without a selection runs the
		// best match.
		if e.searching && !selected && len(e.menu.Items()) > 0 {
			e.menu.Next()
		}

		e.accept()

		return e.finish(Accepted)
	case "backspace":
		// Backspace on an empty query leaves the search.
		if e.searching && !selected && e.input.Value() == "" {
			e.searching = false
			e.refresh()

			return e, nil
		}
	}

	e.accept()

	return e, e.edit(msg)
}

func (e *Editor) finish(r Result) (tea.Model, tea.Cmd) {
	e.result = r
	if r == Accepted {
		e.searching = false
		e.history.Add(strings.TrimSpace(e.input.Value()))
	}

	return e, tea.Quit
}

// edit passes msg to the text input and updates the menu.
func (e *Editor) edit(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	e.input, cmd = e.input.Update(msg)
	e.refresh()

	return cmd
}

func (e *Editor) source() Source {
	if e.searching {
		return e.search
	}

	return e.complete
}

func (e *Editor) value() ([]rune, int) {
	return []rune(e.input.Value()), e.input.Position()
}

// refresh refills the menu when the mode, the line or the cursor changed.
func (e *Editor) refresh() {
	line, cursor := e.value()

	key := strconv.FormatBool(e.searching) + "\x00" + strconv.Itoa(cursor) + "\x00" + string(line)
	if key == e.suggestedFor {
		return
	}

	e.suggestedFor = key
	e.menu.SetItems(e.source().Suggest(line, cursor))
}

// accept puts the selected suggestion into the line. A search ends with it.
func (e *Editor) accept() {
	s, ok := e.menu.Selected()
	if !ok {
		return
	}

	line, cursor := e.value()
	line, cursor = e.source().Apply(line, cursor, s)

	e.searching = false
	e.input.SetValue(string(line))
	e.input.SetCursor(cursor)
	e.menu.Reset()
	e.refresh()
}

func (e *Editor) preview() ([]rune, int) {
	line, cursor := e.value()
	if s, ok := e.menu.Selected(); ok {
		return e.source().Apply(line, cursor, s)
	}

	return line, cursor
}

func (e *Editor) setLine(line string) {
	e.input.SetValue(line)
	e.input.CursorEnd()
	e.refresh()
}
