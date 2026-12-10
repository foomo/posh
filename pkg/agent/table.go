package agent

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

type tableOptions struct {
	hasHeader bool
}

// TableOption configures Table.
type TableOption func(*tableOptions)

// WithHeader marks the first row of the data as a header row. In agent mode the
// header cells become the JSON object keys; without it rows are emitted as
// positional arrays.
func WithHeader() TableOption {
	return func(o *tableOptions) {
		o.hasHeader = true
	}
}

// Table renders tabular data, emitting JSON in agent mode and a lipgloss table
// otherwise.
//
// Commands should prefer this over rendering a table directly: a table
// is human-formatted, colored text that an agent cannot parse, and this
// keeps both paths in one call rather than requiring every command to branch.
//
// With WithHeader, rows are emitted as objects keyed by the header cells:
//
//	{"rows":[{"Name":"prod","Status":"ok"}]}
//
// Without it, rows are emitted as positional arrays:
//
//	{"rows":[["prod","ok"]]}
//
// In JSON, cell values are never wrapped or truncated to the terminal width,
// which would corrupt long values with embedded newlines.
func Table(data [][]string, opts ...TableOption) error {
	var o tableOptions
	for _, opt := range opts {
		opt(&o)
	}

	return Render(
		func() any { return TableRows(data, o.hasHeader) },
		func() error {
			t := NewTable(o.hasHeader)
			if o.hasHeader && len(data) > 0 {
				t = t.Headers(data[0]...).Rows(data[1:]...)
			} else {
				t = t.Rows(data...)
			}

			_, err := lipgloss.Println(t)

			return err
		},
	)
}

// NewTable returns the borderless lipgloss table Table renders with, for
// commands that render a table themselves, so all tables look the same.
func NewTable(hasHeader bool) *table.Table {
	return table.New().
		Border(lipgloss.NormalBorder()).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).
		BorderHeader(hasHeader).
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle().Padding(0, 1)
			if row == table.HeaderRow {
				s = s.Bold(true)
			}

			return s
		})
}

// TableJSON is the agent-mode representation of a table. Rows are either
// map[string]string (with a header) or []string (without).
type TableJSON struct {
	Rows []any `json:"rows"`
}

// TableRows converts table data into its agent-mode representation.
//
// It is exported for commands that need to embed rows in a larger payload
// rather than emit a table on its own; most callers want Table instead.
func TableRows(data [][]string, hasHeader bool) TableJSON {
	ret := TableJSON{Rows: []any{}}

	if len(data) == 0 {
		return ret
	}

	if !hasHeader {
		for _, row := range data {
			ret.Rows = append(ret.Rows, row)
		}

		return ret
	}

	header, body := data[0], data[1:]

	for _, row := range body {
		entry := make(map[string]string, len(header))

		for i, key := range header {
			if i < len(row) {
				entry[key] = row[i]
			} else {
				// Ragged row: emit the key so consumers see a stable shape.
				entry[key] = ""
			}
		}

		ret.Rows = append(ret.Rows, entry)
	}

	return ret
}
