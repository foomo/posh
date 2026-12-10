package log

import (
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

type (
	// Term writes human-formatted, colored log lines to the terminal.
	Term struct {
		name  string
		level Level
		out   io.Writer
	}
	TermOption func(*Term)
)

var (
	termStyleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Green)
	termStyleDebug   = lipgloss.NewStyle().Faint(true)
	termStyleInfo    = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	termStyleWarn    = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	termStyleError   = lipgloss.NewStyle().Foreground(lipgloss.Red)
	termStyleName    = lipgloss.NewStyle().Faint(true)
)

const (
	termIconSuccess = "✓"
	termIconDebug   = "⛏︎"
	termIconInfo    = "⎈"
	termIconWarn    = "⚠"
	termIconError   = "⛌"
	termIconFatal   = "⛔︎"
)

// ------------------------------------------------------------------------------------------------
// ~ Options
// ------------------------------------------------------------------------------------------------

// TermWithDisableColor strips all styling from lipgloss output, not just this
// logger's: tables, trees and the flair write through the same lipgloss.Writer.
// NoTTY rather than Ascii, which would still emit bold and faint codes.
func TermWithDisableColor(v bool) TermOption {
	return func(o *Term) {
		if v {
			lipgloss.Writer.Profile = colorprofile.NoTTY
		}
	}
}

func TermWithLevel(v Level) TermOption {
	return func(o *Term) {
		o.level = v
	}
}

// ------------------------------------------------------------------------------------------------
// ~ Constructor
// ------------------------------------------------------------------------------------------------

func NewTerm(opts ...TermOption) *Term {
	inst := &Term{
		level: LevelError,
		out:   lipgloss.Writer,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(inst)
		}
	}

	return inst
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

func (l *Term) Level() Level {
	return l.level
}

func (l *Term) IsLevel(v Level) bool {
	return l.level <= v
}

func (l *Term) Named(name string) Logger {
	clone := *l
	clone.name = name

	return &clone
}

func (l *Term) Print(a ...any) {
	l.println(l.prefix(a))
}

func (l *Term) Printf(format string, a ...any) {
	l.Print(fmt.Sprintf(format, a...))
}

func (l *Term) Success(a ...any) {
	l.print(termStyleSuccess, termIconSuccess, a)
}

func (l *Term) Successf(format string, a ...any) {
	l.Success(fmt.Sprintf(format, a...))
}

func (l *Term) Trace(a ...any) {
	if l.IsLevel(LevelTrace) {
		l.print(termStyleDebug, termIconDebug, a)
	}
}

// Tracef calls print itself, not Trace, so the call site print reports is
// the same frame depth as for Trace.
func (l *Term) Tracef(format string, a ...any) {
	if l.IsLevel(LevelTrace) {
		l.print(termStyleDebug, termIconDebug, []any{fmt.Sprintf(format, a...)})
	}
}

func (l *Term) Debug(a ...any) {
	if l.IsLevel(LevelDebug) {
		l.print(termStyleDebug, termIconDebug, a)
	}
}

// Debugf calls print itself, not Debug, for the same reason as Tracef.
func (l *Term) Debugf(format string, a ...any) {
	if l.IsLevel(LevelDebug) {
		l.print(termStyleDebug, termIconDebug, []any{fmt.Sprintf(format, a...)})
	}
}

func (l *Term) Info(a ...any) {
	if l.IsLevel(LevelInfo) {
		l.print(termStyleInfo, termIconInfo, a)
	}
}

func (l *Term) Infof(format string, a ...any) {
	l.Info(fmt.Sprintf(format, a...))
}

func (l *Term) Warn(a ...any) {
	if l.IsLevel(LevelWarn) {
		l.print(termStyleWarn, termIconWarn, a)
	}
}

func (l *Term) Warnf(format string, a ...any) {
	l.Warn(fmt.Sprintf(format, a...))
}

func (l *Term) Error(a ...any) {
	if l.IsLevel(LevelError) {
		l.print(termStyleError, termIconError, a)
	}
}

func (l *Term) Errorf(format string, a ...any) {
	l.Error(fmt.Sprintf(format, a...))
}

// Fatal prints and panics, as the PTerm logger it replaces did.
func (l *Term) Fatal(a ...any) {
	l.print(termStyleError, termIconFatal, a)
	panic("")
}

func (l *Term) Fatalf(format string, a ...any) {
	l.Fatal(fmt.Sprintf(format, a...))
}

func (l *Term) Must(err error) {
	if err != nil {
		l.Fatal(err.Error())
	}
}

func (l *Term) SlogHandler() slog.Handler {
	return newSlogHandler(l)
}

// ------------------------------------------------------------------------------------------------
// ~ Private methods
// ------------------------------------------------------------------------------------------------

func (l *Term) print(style lipgloss.Style, icon string, a []any) {
	ret := []any{style.Render(icon)}
	// At trace level debug lines carry their call site, as PTerm's
	// ShowLineNumber did. Skip: print, the level method, its caller.
	if l.level <= LevelTrace && icon == termIconDebug {
		if _, file, line, ok := runtime.Caller(2); ok {
			ret = append(ret, termStyleDebug.Render(fmt.Sprintf("%s:%d", filepath.Base(file), line)))
		}
	}

	l.println(append(ret, l.prefix(a)...))
}

// println writes to out directly: out already downsamples colors, and
// lipgloss.Fprintln would wrap it in a second, non-terminal writer that strips
// every color.
func (l *Term) println(a []any) {
	_, _ = fmt.Fprintln(l.out, sprintSpaced(a))
}

func (l *Term) prefix(a []any) []any {
	var ret []any
	if l.name != "" && l.IsLevel(LevelDebug) {
		ret = append(ret, termStyleName.Render(fmt.Sprintf("[%s]", l.name)))
	}

	return append(ret, a...)
}
