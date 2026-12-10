package log_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/foomo/posh/pkg/log"
	"github.com/stretchr/testify/assert"
)

func newTestTerm(level log.Level, profile colorprofile.Profile) (*log.Term, *bytes.Buffer) {
	var buf bytes.Buffer

	l := log.NewTerm(log.TermWithLevel(level))
	log.SetTermWriter(l, &colorprofile.Writer{Forward: &buf, Profile: profile})

	return l, &buf
}

func TestTerm_Level(t *testing.T) {
	l, buf := newTestTerm(log.LevelWarn, colorprofile.NoTTY)

	l.Debug("debug")
	l.Info("info")
	l.Warn("warn")
	l.Errorf("error %d", 1)

	assert.Equal(t, "⚠ warn\n⛌ error 1\n", buf.String())
}

func TestTerm_Color(t *testing.T) {
	l, buf := newTestTerm(log.LevelInfo, colorprofile.ANSI)
	l.Info("info")
	assert.Contains(t, buf.String(), "\x1b[36m", "colored profile must keep colors")

	l, buf = newTestTerm(log.LevelInfo, colorprofile.Ascii)
	l.Info("info")
	assert.NotContains(t, buf.String(), "\x1b[36m", "ascii profile must strip colors")
}

func TestTerm_Fatal(t *testing.T) {
	l, buf := newTestTerm(log.LevelError, colorprofile.NoTTY)

	assert.Panics(t, func() { l.Fatal("boom") })
	assert.Equal(t, "⛔︎ boom\n", buf.String())
}

func TestTerm_Caller(t *testing.T) {
	l, buf := newTestTerm(log.LevelTrace, colorprofile.NoTTY)

	l.Debug("a")
	l.Debugf("%s", "b")
	l.Trace("c")
	l.Tracef("%s", "d")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	assert.Len(t, lines, 4)

	for _, line := range lines {
		assert.Contains(t, line, "term_test.go:", "call site must be the caller, not the logger")
	}
}

type secret string

func (secret) LogValue() slog.Value { return slog.StringValue("REDACTED") }

func TestTerm_SlogHandler_LogValuer(t *testing.T) {
	l, buf := newTestTerm(log.LevelInfo, colorprofile.NoTTY)

	slog.New(l.SlogHandler()).Info("x", "tok", secret("hunter2"))

	assert.Equal(t, "⎈ x tok: REDACTED\n", buf.String())
}

func TestTerm_SlogHandler(t *testing.T) {
	l, buf := newTestTerm(log.LevelInfo, colorprofile.NoTTY)
	s := slog.New(l.SlogHandler()).With("a", 1)

	s.Debug("hidden")
	s.Info("shown", "b", "x")
	s.Error("failed")

	assert.Equal(t, "⎈ shown a: 1 b: x\n⛌ failed a: 1\n", buf.String())
	assert.NotContains(t, buf.String(), "hidden")
}
