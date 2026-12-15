# Theming

The interactive prompt can be colored with one of the four
[Catppuccin](https://catppuccin.com) palettes. It is **opt-in**: without the
`prompt.theme` key, posh uses the same colors it always has.

```yaml
prompt:
  theme: mocha
```

| Flavor | Background |
| --- | --- |
| `mocha` | dark |
| `macchiato` | dark |
| `frappe` | dark |
| `latte` | light |

There is no flag and no environment variable — the flavor is a project
decision, so it lives in `.posh.yaml` alongside the rest of the prompt
configuration. An unknown name fails at startup rather than falling back
silently, so a typo surfaces immediately.

## Scope

Theming affects the **prompt only**: the cursor prefix, the
completion dropdown (suggestions, descriptions and the scrollbar) and the label
of the history search. What you type keeps the terminal's own color. Log output,
tables, trees, the startup banner and pre-flight checks are unchanged.

The dropdown is the part worth setting: the default colors are white on
cyan with black-on-turquoise descriptions, which is hard to read on a light
background. `theme: latte` is the fix.

## Fidelity

The prompt renders the exact Catppuccin values. A terminal with 256 colors gets
the nearest ones.

On a terminal with only 16 colors, each role has a hand-picked ANSI slot. If you
run a Catppuccin *terminal* theme, those slots already hold Catppuccin values.
When the terminal reports no color support at all, or with `NO_COLOR=1`, the
theme yields the terminal's defaults.

## For plugin authors

The scaffolded plugin passes the key through:

```go
prompt.New(p.l,
    prompt.WithTitle(cfg.Title),
    prompt.WithTheme(cfg.Theme),
    // ...
)
```

An existing shell that predates this option keeps its current colors until
`prompt.WithTheme(cfg.Theme)` is added to its own `plugin.go`.

The palette is also readable directly, keyed by semantic role rather than color
name:

```go
import "github.com/foomo/posh/pkg/theme"

t, err := theme.Resolve("latte")   // nil when the string is empty
if t != nil {
    hex := t.Hex(theme.RoleWarning)     // "#df8e1d"
    col := t.Color(theme.RoleWarning)   // what the terminal can render, for lipgloss
}
```

Roles: `RoleText`, `RoleMuted`, `RolePrimary`, `RoleSecondary`, `RoleSuccess`,
`RoleWarning`, `RoleError`, `RoleInfo`, `RoleDebug`, `RoleSurface`.

Custom palettes are not supported — the four Catppuccin flavors are the whole
set.
