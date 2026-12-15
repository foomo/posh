package theme

import (
	"os"

	"github.com/charmbracelet/colorprofile"
)

// Capability is how much color the terminal can render.
type Capability int

const (
	CapabilityNone Capability = iota
	Capability16
	Capability256
	CapabilityTrueColor
)

// DetectCapability reports what the current terminal supports. It detects it as
// Bubble Tea does for the prompt, so that the colors chosen here are the ones
// the prompt renders.
func DetectCapability() Capability {
	switch colorprofile.Detect(os.Stdout, os.Environ()) {
	case colorprofile.TrueColor:
		return CapabilityTrueColor
	case colorprofile.ANSI256:
		return Capability256
	case colorprofile.ANSI:
		return Capability16
	default:
		return CapabilityNone
	}
}

func (c Capability) String() string {
	switch c {
	case CapabilityNone:
		return "none"
	case Capability16:
		return "16"
	case Capability256:
		return "256"
	case CapabilityTrueColor:
		return "truecolor"
	default:
		return "unknown"
	}
}
