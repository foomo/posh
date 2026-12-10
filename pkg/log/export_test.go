package log

import (
	"io"
)

// SetTermWriter redirects a Term for the black-box log_test package, so tests
// can pin the color profile and inspect the output.
func SetTermWriter(l *Term, w io.Writer) {
	l.out = w
}
