// Package suggest holds the suggestions commands offer for completion and the
// filters that narrow them down to what was typed.
package suggest

// Suggest is one suggestion: the text it completes to and what it means.
type Suggest struct {
	Text        string
	Description string
}
