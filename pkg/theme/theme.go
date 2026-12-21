// Package theme provides the Catppuccin palettes used to color the
// interactive prompt.
//
// It is opt-in: a project selects a flavor via the `prompt.theme` key in
// .posh.yaml, and without it posh keeps its previous, unthemed colors.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/pkg/errors"
)

type (
	// Theme is a resolved palette: a flavor plus the terminal capability its
	// colors have been projected onto.
	Theme struct {
		flavor     Flavor
		capability Capability
		hex        map[Role]string
	}
	Option func(*Theme) error
)

// ------------------------------------------------------------------------------------------------
// ~ Options
// ------------------------------------------------------------------------------------------------

func WithFlavor(v Flavor) Option {
	return func(o *Theme) error {
		if _, ok := palettes[v]; !ok {
			return errors.Errorf("unknown theme flavor %q", v)
		}

		o.flavor = v

		return nil
	}
}

// WithCapability pins the color tier instead of detecting it. Intended for
// tests: production code should let New detect the terminal.
func WithCapability(v Capability) Option {
	return func(o *Theme) error {
		o.capability = v
		return nil
	}
}

// ------------------------------------------------------------------------------------------------
// ~ Constructor
// ------------------------------------------------------------------------------------------------

func New(opts ...Option) (*Theme, error) {
	inst := &Theme{
		flavor:     DefaultFlavor,
		capability: DetectCapability(),
	}

	for _, opt := range opts {
		if opt != nil {
			if err := opt(inst); err != nil {
				return nil, err
			}
		}
	}

	palette, ok := palettes[inst.flavor]
	if !ok {
		return nil, errors.Errorf("no palette for flavor %q", inst.flavor)
	}

	inst.hex = palette

	return inst, nil
}

// ------------------------------------------------------------------------------------------------
// ~ Getter
// ------------------------------------------------------------------------------------------------

func (t *Theme) Flavor() Flavor {
	return t.flavor
}

func (t *Theme) Capability() Capability {
	return t.capability
}

func (t *Theme) IsDark() bool {
	return t.flavor.IsDark()
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

// Hex returns the role's exact Catppuccin value.
func (t *Theme) Hex(r Role) string {
	return t.hex[r]
}

// Color returns the role as the terminal can render it: the exact Catppuccin
// value, its ANSI slot on a 16-color terminal, or no color at all.
//
// The slots are hand-mapped rather than derived: the nearest-color conversion
// maps several roles to the same slot, which would erase the distinctions in
// precisely the tier that cannot afford to lose them.
func (t *Theme) Color(r Role) color.Color {
	switch t.capability {
	case CapabilityNone:
		return lipgloss.NoColor{}
	case Capability16:
		if c, ok := ansi16[t.flavor][r]; ok {
			return c
		}

		return lipgloss.NoColor{}
	default:
		return lipgloss.Color(t.hex[r])
	}
}
