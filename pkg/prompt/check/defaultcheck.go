package check

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/foomo/posh/pkg/agent"
	"github.com/foomo/posh/pkg/log"
	"golang.org/x/sync/errgroup"
)

func DefaultCheck(ctx context.Context, l log.Logger, checkers []Checker) error {
	var (
		mu   sync.Mutex
		wg   errgroup.Group
		data [][]string
	)
	// wg.SetLimit(3)

	for _, checker := range checkers {
		wg.Go(func() error {
			cancelCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			infos := checker(cancelCtx, l)

			mu.Lock()
			defer mu.Unlock()

			for _, info := range infos {
				var style lipgloss.Style

				switch info.Status {
				case StatusFailure:
					style = lipgloss.NewStyle().Foreground(lipgloss.Red)

					if info.Icon == "" {
						info.Icon = "⚡︎"
					}
				case StatusWarning:
					style = lipgloss.NewStyle().Foreground(lipgloss.Yellow)

					if info.Icon == "" {
						info.Icon = "◉"
					}
				case StatusSuccess:
					style = lipgloss.NewStyle().Foreground(lipgloss.Green)

					if info.Icon == "" {
						info.Icon = "⚫︎"
					}
				default:
					style = lipgloss.NewStyle().Faint(true)

					if info.Icon == "" {
						info.Icon = "○"
					}
				}

				data = append(data, []string{
					style.Render(info.Icon),
					info.Name,
					style.Render(info.Note),
				})
			}

			return nil
		})
	}

	if err := wg.Wait(); err != nil {
		return err
	}

	slices.SortFunc(data, func(a, b []string) int {
		return strings.Compare(a[1], b[1])
	})

	// Rendered directly rather than via agent.Table: cells here carry color
	// escapes, and command.Check handles the agent path from the structured
	// []Info before any of this formatting is applied.
	_, err := lipgloss.Println(agent.NewTable(false).Rows(data...))

	return err
}
