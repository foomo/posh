package theme_test

import (
	"image/color"
	"regexp"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/foomo/posh/pkg/theme"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var hexRe = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func TestPalettesAreComplete(t *testing.T) {
	t.Parallel()

	for _, flavor := range theme.Flavors() {
		t.Run(flavor.String(), func(t *testing.T) {
			t.Parallel()

			subject, err := theme.New(theme.WithFlavor(flavor))
			require.NoError(t, err)

			for _, role := range theme.Roles() {
				assert.Regexp(t, hexRe, subject.Hex(role), "role %s has no hex", role)
				assert.NotEqual(t, "unknown", role.String())
			}
		})
	}
}

// TestANSIColorsAreComplete covers the 16-color tier: a missing entry would
// silently fall back to the terminal default.
func TestANSIColorsAreComplete(t *testing.T) {
	t.Parallel()

	for _, flavor := range theme.Flavors() {
		t.Run(flavor.String(), func(t *testing.T) {
			t.Parallel()

			subject, err := theme.New(theme.WithFlavor(flavor), theme.WithCapability(theme.Capability16))
			require.NoError(t, err)

			for _, role := range theme.Roles() {
				assert.NotEqual(t, lipgloss.NoColor{}, subject.Color(role),
					"role %s falls back to the default color", role)
			}
		})
	}
}

// TestANSIColorsMatchCatppuccin pins the 16-color mapping to Catppuccin's
// own published ANSI slots (the `ansiColors` block of catppuccin/palette).
//
// That mapping puts each palette's signature colors in the *normal* SGR slots
// and variant shades in the bright ones, so a role mapped to a bright slot
// renders a different shade than intended on a Catppuccin terminal — which is
// exactly the setup this tier exists to serve. An earlier version of the table
// used bright slots throughout for the dark flavors and was one shade off on
// six of the nine roles.
func TestANSIColorsMatchCatppuccin(t *testing.T) {
	t.Parallel()

	// The roles whose Catppuccin color IS the normal ANSI slot for that hue,
	// so the expectation is exact rather than nearest-neighbour.
	exact := map[theme.Role]color.Color{
		theme.RoleSuccess: lipgloss.Green,  // green
		theme.RoleWarning: lipgloss.Yellow, // yellow
		theme.RoleError:   lipgloss.Red,    // red
	}

	for _, flavor := range theme.Flavors() {
		t.Run(flavor.String(), func(t *testing.T) {
			t.Parallel()

			subject, err := theme.New(theme.WithFlavor(flavor), theme.WithCapability(theme.Capability16))
			require.NoError(t, err)

			for role, want := range exact {
				assert.Equal(t, want, subject.Color(role),
					"role %s must use the normal ANSI slot so a Catppuccin terminal renders the exact palette color", role)
			}
		})
	}
}

// TestSurfaceContrast guards the completion dropdown: every role drawn on the
// Surface background must use a different ANSI slot, or it renders invisible.
// An earlier version drew Muted text on a Muted background.
func TestSurfaceContrast(t *testing.T) {
	t.Parallel()

	for _, flavor := range theme.Flavors() {
		t.Run(flavor.String(), func(t *testing.T) {
			t.Parallel()

			subject, err := theme.New(theme.WithFlavor(flavor), theme.WithCapability(theme.Capability16))
			require.NoError(t, err)

			surface := subject.Color(theme.RoleSurface)
			for _, role := range []theme.Role{theme.RoleText, theme.RoleMuted} {
				assert.NotEqual(t, surface, subject.Color(role), "role %s is invisible on surface", role)
			}
		})
	}
}

// TestFlavorsDiffer pins the user-visible promise: a light flavor must not
// render like a dark one.
func TestFlavorsDiffer(t *testing.T) {
	t.Parallel()

	mocha, err := theme.New(theme.WithFlavor(theme.FlavorMocha), theme.WithCapability(theme.CapabilityTrueColor))
	require.NoError(t, err)

	latte, err := theme.New(theme.WithFlavor(theme.FlavorLatte))
	require.NoError(t, err)

	assert.True(t, mocha.IsDark())
	assert.False(t, latte.IsDark())

	for _, role := range []theme.Role{theme.RoleText, theme.RolePrimary, theme.RoleError, theme.RoleMuted} {
		assert.NotEqual(t, mocha.Hex(role), latte.Hex(role), "role %s should differ between flavors", role)
	}

	assert.Equal(t, lipgloss.Color(mocha.Hex(theme.RoleText)), mocha.Color(theme.RoleText))

	// The text role in particular has to flip on 16 colors too, or the menu is
	// illegible on one of the two backgrounds.
	mocha, err = theme.New(theme.WithFlavor(theme.FlavorMocha), theme.WithCapability(theme.Capability16))
	require.NoError(t, err)

	latte, err = theme.New(theme.WithFlavor(theme.FlavorLatte), theme.WithCapability(theme.Capability16))
	require.NoError(t, err)

	assert.NotEqual(t, mocha.Color(theme.RoleText), latte.Color(theme.RoleText))
	assert.NotEqual(t, mocha.Color(theme.RoleSurface), latte.Color(theme.RoleSurface))
}

// TestDetectCapability pins the terminals that were taken for more colors than
// they have, or colored against the user's wish.
func TestDetectCapability(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want theme.Capability
	}{
		{name: "xterm", env: map[string]string{"TERM": "xterm"}, want: theme.Capability16},
		{name: "256 colors", env: map[string]string{"TERM": "xterm-256color"}, want: theme.Capability256},
		{name: "truecolor", env: map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, want: theme.CapabilityTrueColor},
		{name: "dumb", env: map[string]string{"TERM": "dumb"}, want: theme.CapabilityNone},
		{name: "no color", env: map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1"}, want: theme.CapabilityNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"COLORTERM", "NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "TMUX", "WT_SESSION"} {
				t.Setenv(key, "")
			}

			t.Setenv("TTY_FORCE", "1")

			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			assert.Equal(t, tt.want, theme.DetectCapability())
		})
	}
}

func TestNoColorYieldsDefaults(t *testing.T) {
	t.Parallel()

	subject, err := theme.New(theme.WithFlavor(theme.FlavorMocha), theme.WithCapability(theme.CapabilityNone))
	require.NoError(t, err)

	for _, role := range theme.Roles() {
		assert.Equal(t, lipgloss.NoColor{}, subject.Color(role))
	}
}

func TestParseFlavor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    theme.Flavor
		wantErr bool
	}{
		{name: "lowercase", input: "mocha", want: theme.FlavorMocha},
		{name: "mixed case", input: "Latte", want: theme.FlavorLatte},
		{name: "surrounding space", input: "  frappe  ", want: theme.FlavorFrappe},
		{name: "macchiato", input: "macchiato", want: theme.FlavorMacchiato},
		{name: "unknown", input: "solarized", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := theme.ParseFlavor(tt.input)
			if tt.wantErr {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestResolveUnconfigured is the whole opt-in contract: no flavor means no
// theme, which callers use to keep their previous colors untouched.
func TestResolveUnconfigured(t *testing.T) {
	t.Parallel()

	subject, err := theme.Resolve("")
	require.NoError(t, err)
	assert.Nil(t, subject)
}

func TestResolveConfigured(t *testing.T) {
	t.Parallel()

	subject, err := theme.Resolve("latte")
	require.NoError(t, err)
	require.NotNil(t, subject)
	assert.Equal(t, theme.FlavorLatte, subject.Flavor())
}

// TestResolveRejectsUnknown covers a typo in something the user wrote: it must
// surface rather than silently render a different theme.
func TestResolveRejectsUnknown(t *testing.T) {
	t.Parallel()

	_, err := theme.Resolve("nord")
	require.Error(t, err)
}
