package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// The 16-color mapping is hand-written rather than computed.
//
// gookit's RGBColor.Basic() picks the nearest basic color by RGB distance,
// which for Catppuccin's low-saturation palette collapses almost every Mocha
// role onto white — nine roles rendered identically, and no visible difference
// between the dark and light flavors. A terminal with only these 16 slots is
// precisely where the distinctions matter most, so they are chosen by hand.
//
// Slots are picked to match Catppuccin's own published ANSI mapping
// (the `ansiColors` block of catppuccin/palette), so that on a terminal
// running a Catppuccin theme the prompt renders the intended colors exactly.
// That mapping puts each palette's signature colors in the *normal* slots
// (30-37) — Mocha's ANSI red is #f38ba8, the same value as its `red` — and
// uses the bright slots (90-97) for variant shades. Both dark and light
// flavors therefore use normal slots for the semantic roles; only the
// grays differ, since those must contrast with opposite backgrounds.
//
// The exceptions are deliberate:
//
//   - Primary maps to magenta even though Catppuccin's ANSI magenta is `pink`
//     rather than `mauve`. Magenta is the closest slot in hue, and picking by
//     RGB distance instead would land on white and erase the role.
//   - Secondary maps to blue and Info to cyan, matching `sapphire` and `sky`
//     by hue; both are near-neighbours of the exact ANSI values.
//
//   - Muted maps to the normal white slot (`subtext0`) on dark flavors and to
//     bright black (`subtext0`) on Latte. Both land on the same Catppuccin
//     color, and both stay legible on Surface. The bright-black slot on dark
//     flavors is `surface2`, which is nearly invisible on `surface1`.
//   - Surface maps to the slot that holds `surface1`: normal black on dark
//     flavors, bright white on Latte. It is the only slot that is neither the
//     terminal background nor a text color.
//
// The three dark flavors share a mapping: they differ only in shade, which 16
// colors cannot express anyway.

var ansi16Dark = map[Role]color.Color{
	RoleText:      lipgloss.BrightWhite, // bright white: brightest against a dark bg
	RoleMuted:     lipgloss.White,       // white
	RolePrimary:   lipgloss.Magenta,     // magenta
	RoleSecondary: lipgloss.Blue,        // blue
	RoleSuccess:   lipgloss.Green,       // green
	RoleWarning:   lipgloss.Yellow,      // yellow
	RoleError:     lipgloss.Red,         // red
	RoleInfo:      lipgloss.Cyan,        // cyan
	RoleDebug:     lipgloss.BrightBlack, // bright black
	RoleSurface:   lipgloss.Black,       // black
}

var ansi16Light = map[Role]color.Color{
	RoleText:      lipgloss.Black,       // darkest against a light bg
	RoleMuted:     lipgloss.BrightBlack, // bright black
	RolePrimary:   lipgloss.Magenta,     // magenta
	RoleSecondary: lipgloss.Cyan,        // cyan
	RoleSuccess:   lipgloss.Green,       // green
	RoleWarning:   lipgloss.Yellow,      // yellow
	RoleError:     lipgloss.Red,         // red
	RoleInfo:      lipgloss.Blue,        // blue
	RoleDebug:     lipgloss.White,       // white
	RoleSurface:   lipgloss.BrightWhite, // bright white
}

var ansi16 = map[Flavor]map[Role]color.Color{
	FlavorMocha:     ansi16Dark,
	FlavorMacchiato: ansi16Dark,
	FlavorFrappe:    ansi16Dark,
	FlavorLatte:     ansi16Light,
}
