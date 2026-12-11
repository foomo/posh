package log

import (
	"context"
	"log/slog"
	"strings"
)

// slogHandler routes slog records to a Logger, so level filtering and styling
// live in the Logger alone.
type slogHandler struct {
	l     Logger
	attrs []slog.Attr
}

func newSlogHandler(l Logger) *slogHandler {
	return &slogHandler{l: l}
}

func (s *slogHandler) Enabled(_ context.Context, level slog.Level) bool {
	switch {
	case level < slog.LevelInfo:
		return s.l.IsLevel(LevelDebug)
	case level < slog.LevelWarn:
		return s.l.IsLevel(LevelInfo)
	case level < slog.LevelError:
		return s.l.IsLevel(LevelWarn)
	default:
		return s.l.IsLevel(LevelError)
	}
}

func (s *slogHandler) Handle(_ context.Context, record slog.Record) error {
	var msg strings.Builder
	msg.WriteString(record.Message)

	write := func(attr slog.Attr) bool {
		msg.WriteString(" " + attr.Key + ": " + attr.Value.Resolve().String())
		return true
	}
	for _, attr := range s.attrs {
		write(attr)
	}

	record.Attrs(write)

	switch {
	case record.Level < slog.LevelInfo:
		s.l.Debug(msg.String())
	case record.Level < slog.LevelWarn:
		s.l.Info(msg.String())
	case record.Level < slog.LevelError:
		s.l.Warn(msg.String())
	default:
		s.l.Error(msg.String())
	}

	return nil
}

func (s *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *s
	clone.attrs = append(append([]slog.Attr{}, s.attrs...), attrs...)

	return &clone
}

// WithGroup is not supported; attributes stay flat.
func (s *slogHandler) WithGroup(string) slog.Handler {
	return s
}
