package editor

// History steps through past lines, newest last, keeping the line being
// typed to come back to.
type History struct {
	lines []string
	pos   int
	draft string
}

// ------------------------------------------------------------------------------------------------
// ~ Constructor
// ------------------------------------------------------------------------------------------------

// NewHistory returns a history of lines, oldest first.
func NewHistory(lines []string) *History {
	return &History{lines: lines, pos: len(lines)}
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

// Add appends line unless it repeats the newest one, and returns to the end.
func (h *History) Add(line string) {
	if n := len(h.lines); line != "" && (n == 0 || h.lines[n-1] != line) {
		h.lines = append(h.lines, line)
	}

	h.Rewind()
}

// Rewind returns to the end of the history, the line being typed.
func (h *History) Rewind() {
	h.pos, h.draft = len(h.lines), ""
}

// Older returns the line before the current one. current is the line being
// typed, kept for Newer when leaving the end.
func (h *History) Older(current string) (string, bool) {
	if h.pos == 0 {
		return "", false
	}

	if h.pos == len(h.lines) {
		h.draft = current
	}

	h.pos--

	return h.lines[h.pos], true
}

// Newer returns the line after the current one, or the line being typed.
func (h *History) Newer() (string, bool) {
	if h.pos >= len(h.lines) {
		return "", false
	}

	h.pos++
	if h.pos == len(h.lines) {
		return h.draft, true
	}

	return h.lines[h.pos], true
}
