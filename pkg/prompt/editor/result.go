package editor

// Result is how the editor finished.
type Result int

const (
	// Pending is an editor still reading.
	Pending Result = iota
	// Accepted is a line entered with Enter.
	Accepted
	// Interrupted is a line discarded with Ctrl+C.
	Interrupted
	// Exited is Ctrl+D on an empty line.
	Exited
	// Cleared is Ctrl+L: the caller clears the screen, then calls Resume
	// and runs the editor again. In inline mode Bubble Tea can clear only
	// its own frame.
	Cleared
)
