package prompt

import (
	"errors"
)

// historySource gives readline the lines of posh's history, oldest first.
// Readline appends each accepted line; execute persists it to posh's history.
type historySource struct {
	lines []string
}

func newHistorySource(lines []string) *historySource {
	return &historySource{lines: lines}
}

// Write appends line unless it repeats the last one.
func (h *historySource) Write(line string) (int, error) {
	if n := len(h.lines); n == 0 || h.lines[n-1] != line {
		h.lines = append(h.lines, line)
	}

	return len(h.lines), nil
}

func (h *historySource) GetLine(pos int) (string, error) {
	if pos < 0 || pos >= len(h.lines) {
		return "", errors.New("history line out of range")
	}

	return h.lines[pos], nil
}

func (h *historySource) Len() int {
	return len(h.lines)
}

func (h *historySource) Dump() any {
	return h.lines
}
