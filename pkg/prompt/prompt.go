package prompt

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"os"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/foomo/posh/pkg/command"
	"github.com/foomo/posh/pkg/env"
	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt/check"
	"github.com/foomo/posh/pkg/prompt/editor"
	"github.com/foomo/posh/pkg/prompt/flair"
	"github.com/foomo/posh/pkg/prompt/history"
	"github.com/foomo/posh/pkg/prompt/suggest"
	"github.com/foomo/posh/pkg/readline"
	"github.com/foomo/posh/pkg/shell"
	"github.com/foomo/posh/pkg/theme"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/lithammer/fuzzysearch/fuzzy"
	"golang.org/x/sync/errgroup"
)

const (
	historySearchMaxResults = 10
	// wordSeparators end the word a chosen suggestion replaces, so that paths
	// complete one segment at a time.
	wordSeparators = " /"
)

type (
	Prompt struct {
		l             log.Logger
		ctx           context.Context
		title         string
		flair         flair.Flair
		prefix        string
		prefixGit     bool
		check         check.Check
		checkers      check.Checkers
		filter        suggest.Filter
		readline      *readline.Readline
		history       history.History
		historySearch bool
		commands      command.Commands
		aliases       map[string]string
		theme         *theme.Theme
		// runEditor - runs one editor to its end, replaced in tests
		runEditor func(ctx context.Context, inst *editor.Editor) error
	}
	Option func(*Prompt) error
)

// ------------------------------------------------------------------------------------------------
// ~ Options
// ------------------------------------------------------------------------------------------------

func WithTitle(v string) Option {
	return func(o *Prompt) error {
		o.title = v
		return nil
	}
}

func WithFlair(v flair.Flair) Option {
	return func(o *Prompt) error {
		o.flair = v
		return nil
	}
}

func WithPrefix(v string) Option {
	return func(o *Prompt) error {
		o.prefix = v + " › "
		return nil
	}
}

func WithPrefixGit(v bool) Option {
	return func(o *Prompt) error {
		o.prefixGit = v
		return nil
	}
}

func WithCheck(v check.Check) Option {
	return func(o *Prompt) error {
		o.check = v
		return nil
	}
}

func WithCheckers(v ...check.Checker) Option {
	return func(o *Prompt) error {
		o.checkers = append(o.checkers, v...)
		return nil
	}
}

func WithAliases(v map[string]string) Option {
	return func(o *Prompt) error {
		o.aliases = v
		return nil
	}
}

func WithContext(v context.Context) Option {
	return func(o *Prompt) error {
		o.ctx = v
		return nil
	}
}

func WithHistory(v history.History) Option {
	return func(o *Prompt) error {
		o.history = v
		return nil
	}
}

func WithFileHistory(v ...history.FileOption) Option {
	return func(o *Prompt) error {
		if value, err := history.NewFile(o.l, v...); err != nil {
			return err
		} else {
			o.history = value
			return nil
		}
	}
}

func WithCommands(v command.Commands) Option {
	return func(p *Prompt) error {
		p.commands = v
		return nil
	}
}

func WithFilter(v suggest.Filter) Option {
	return func(o *Prompt) error {
		o.filter = v
		return nil
	}
}

func WithHistorySearch(v bool) Option {
	return func(o *Prompt) error {
		o.historySearch = v
		return nil
	}
}

// WithTheme colors the prompt using a Catppuccin flavor: mocha, macchiato,
// frappe or latte. An empty value leaves the prompt's default colors alone.
func WithTheme(v string) Option {
	return func(o *Prompt) error {
		value, err := theme.Resolve(v)
		if err != nil {
			return err
		}

		o.theme = value

		return nil
	}
}

// ------------------------------------------------------------------------------------------------
// ~ Constructor
// ------------------------------------------------------------------------------------------------

func New(l log.Logger, opts ...Option) (*Prompt, error) {
	inst := &Prompt{
		l:         l.Named("prompt"),
		ctx:       context.Background(),
		title:     "posh",
		prefix:    "› ",
		prefixGit: false,
		flair:     flair.DefaultFlair,
		filter:    suggest.FilterCombined,
		check:     check.DefaultCheck,
		history:   history.NewNoop(l),
		commands:  command.Commands{},
		runEditor: func(ctx context.Context, inst *editor.Editor) error {
			_, err := tea.NewProgram(inst, tea.WithContext(ctx)).Run()
			return err
		},
	}

	for _, opt := range opts {
		if opt != nil {
			if err := opt(inst); err != nil {
				return nil, err
			}
		}
	}

	if inst.history != nil {
		inst.commands.Add(command.NewHistory(l, inst.history))
	}

	if value, err := readline.New(l); err != nil {
		return nil, err
	} else {
		inst.readline = value
	}

	return inst, nil
}

// ------------------------------------------------------------------------------------------------
// ~ Getter
// ------------------------------------------------------------------------------------------------

func (s *Prompt) Commands() command.Commands {
	return s.commands
}

// ------------------------------------------------------------------------------------------------
// ~ Public methods
// ------------------------------------------------------------------------------------------------

func (s *Prompt) Run() error {
	histories, err := s.history.Load(s.ctx)
	if err != nil {
		return err
	}

	if err := s.flair(s.title); err != nil {
		return err
	}

	if err := s.check(s.ctx, s.l, s.checkers); err != nil {
		return err
	}

	history := editor.NewHistory(histories)
	styles := s.editorStyles()

	var search editor.Source
	if s.historySearch {
		search = editor.Lines{Search: s.completeHistory}
	}

	var runErr error

loop:
	for {
		inst, err := editor.New(
			editor.WithPrefix(s.livePrefix()),
			editor.WithTitle(s.title),
			editor.WithHistory(history),
			editor.WithComplete(editor.Words{Complete: s.complete, Separators: wordSeparators}),
			editor.WithSearch(search),
			editor.WithStyles(styles),
		)
		if err != nil {
			return err
		}

		for {
			// Stop reading on an error, but still shut the commands down.
			if err := s.runEditor(s.ctx, inst); err != nil {
				runErr = err
				break loop
			}

			if inst.Result() != editor.Cleared {
				break
			}

			// Ctrl+L: clear the screen and edit the same line on.
			fmt.Fprint(os.Stdout, ansi.CursorHomePosition+ansi.EraseEntireScreen)
			inst.Resume()
		}

		if inst.Result() == editor.Exited {
			break loop
		}

		line := strings.TrimSpace(inst.Line())
		if inst.Result() != editor.Accepted || line == "" {
			continue
		}

		if line == "exit" {
			break loop
		}

		s.execute(line)
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.ctx), 3*time.Second)
	defer cancel()

	wg, ctx := errgroup.WithContext(ctx)

	for _, value := range s.commands {
		if v, ok := value.(command.Shutdowner); ok {
			wg.Go(func() error {
				return v.Shutdown(ctx)
			})
		}
	}

	return errors.Join(runErr, wg.Wait())
}

// ------------------------------------------------------------------------------------------------
// ~ Private methods
// ------------------------------------------------------------------------------------------------

// editorStyles returns the editor's colors: the theme's, or the defaults
// without one.
func (s *Prompt) editorStyles() editor.Styles {
	if s.theme == nil || s.theme.Capability() == theme.CapabilityNone {
		return editor.DefaultStyles()
	}

	style := func(fg, bg theme.Role) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(s.theme.Color(fg)).Background(s.theme.Color(bg))
	}

	return editor.Styles{
		Menu: editor.MenuStyles{
			Text:                style(theme.RoleText, theme.RoleSurface),
			SelectedText:        style(theme.RoleSurface, theme.RoleText).Bold(true),
			Description:         style(theme.RoleMuted, theme.RoleSurface),
			SelectedDescription: style(theme.RoleSurface, theme.RoleText),
			Thumb:               lipgloss.NewStyle().Background(s.theme.Color(theme.RoleMuted)),
			Track:               lipgloss.NewStyle().Background(s.theme.Color(theme.RoleSurface)),
		},
		SearchLabel: lipgloss.NewStyle().Foreground(s.theme.Color(theme.RoleMuted)),
	}
}

// livePrefix returns the colored prompt prefix, with the git HEAD when
// WithPrefixGit is set. Run builds it once per line: reading the refs takes
// tens of milliseconds in a repo with a few hundred of them.
func (s *Prompt) livePrefix() string {
	prefix := s.prefix
	if value, ok := s.gitPrefix(); ok {
		prefix = value
	}

	var fg color.Color = lipgloss.Cyan

	if s.theme != nil {
		if s.theme.Capability() == theme.CapabilityNone {
			return prefix
		}

		fg = s.theme.Color(theme.RolePrimary)
	}

	return lipgloss.NewStyle().Foreground(fg).Render(prefix)
}

func (s *Prompt) gitPrefix() (string, bool) {
	if !s.prefixGit {
		return "", false
	}

	r, err := git.PlainOpenWithOptions(env.ProjectRoot(), &git.PlainOpenOptions{})
	if err != nil {
		s.l.Debug("failed to open git repository", "error", err)
		return "", false
	}

	ref, err := r.Head()
	if err != nil {
		s.l.Debug("failed to fetch HEAD", "error", err)
	}

	if ref == nil {
		return "", false
	}

	name := ref.Name().Short()
	if !ref.Name().IsBranch() {
		name = ref.Hash().String()[:7]
	}

	var tags []string

	if t, err := r.Tags(); err == nil {
		_ = t.ForEach(func(reference *plumbing.Reference) error {
			if ref.Hash() == reference.Hash() {
				tags = append(tags, reference.Name().Short())
			}

			return nil
		})
	}

	if len(tags) > 0 {
		name += " ∘ " + strings.Join(tags, ", ")
	}

	return s.prefix[:len(s.prefix)-4] + "(" + name + ") › ", true
}

func (s *Prompt) alias(input string, aliases map[string]string) string {
	for key, value := range aliases {
		if after, ok := strings.CutPrefix(input, key); ok {
			input = value + after
			return input
		}
	}

	return input
}

func (s *Prompt) execute(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	defer s.history.Persist(s.ctx, input)

	input = s.alias(input, s.aliases)

	if err := s.readline.Parse(input); err != nil {
		s.l.Error("failed to parse line:", err.Error())
		return
	}

	ctx := s.context()
	if cmd := s.Commands().Get(s.readline.Cmd()); cmd != nil {
		s.l.Debugf(`executing command:

› %s

%s
`, input, s.readline.String())

		if value, ok := cmd.(command.Validator); ok {
			if err := value.Validate(ctx, s.readline); err != nil {
				s.l.Error(err.Error())
				return
			}
		}

		if err := cmd.Execute(ctx, s.readline); err != nil && err.Error() == "signal: interrupt" {
			s.l.Debug(err.Error())
		} else if err != nil {
			s.l.Error(err.Error())
		}
	} else {
		if err := shell.New(ctx, s.l, input).Run(); err != nil && err.Error() == "signal: interrupt" {
			s.l.Debug(err.Error())
		} else if err != nil {
			s.l.Error(err.Error())
		}
	}
}

// complete returns the suggestions for the text before the cursor.
func (s *Prompt) complete(input string) []suggest.Suggest {
	if strings.TrimSpace(input) == "" {
		return nil
	}

	word := input[strings.LastIndexByte(input, ' ')+1:]

	input = s.alias(input, s.aliases)

	if err := s.readline.Parse(input); err != nil {
		s.l.Debug("failed to parse line:", err.Error())
		return nil
	}

	// return root completion
	if s.readline.IsModeDefault() && s.readline.Args().LenIs(0) {
		var suggests []suggest.Suggest
		for key, value := range s.aliases {
			suggests = append(suggests, suggest.Suggest{Text: key, Description: "Alias: " + value})
		}

		for _, inst := range s.Commands().List() {
			suggests = append(suggests, suggest.Suggest{Text: inst.Name(), Description: inst.Description()})
		}

		return s.filter(suggests, word, true)
	}

	// retrieve command instance
	cmd := s.commands.Get(s.readline.Cmd())
	if cmd == nil {
		return nil
	}

	ctx := s.context()

	switch s.readline.Mode() {
	case readline.ModeArgs:
		if value, ok := cmd.(command.ArgumentCompleter); ok {
			return s.filter(value.CompleteArguments(ctx, s.readline), word, true)
		} else if value, ok := cmd.(command.Completer); ok {
			return s.filter(value.Complete(ctx, s.readline), word, true)
		}
	case readline.ModeFlags:
		if value, ok := cmd.(command.FlagCompleter); ok {
			return s.filter(value.CompleteFlags(ctx, s.readline), word, true)
		} else if value, ok := cmd.(command.Completer); ok {
			return s.filter(value.Complete(ctx, s.readline), word, true)
		}
	case readline.ModeAdditionalArgs:
		if value, ok := cmd.(command.AdditionalArgsCompleter); ok {
			return s.filter(value.CompleteAdditionalArgs(ctx, s.readline), word, true)
		} else if value, ok := cmd.(command.Completer); ok {
			return s.filter(value.Complete(ctx, s.readline), word, true)
		}
	}

	return nil
}

// completeHistory returns the history lines matching query, newest first.
func (s *Prompt) completeHistory(query string) []suggest.Suggest {
	h, err := s.history.Load(context.Background())
	if err != nil {
		return nil
	}

	if len(h) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(h))
	suggests := make([]suggest.Suggest, 0, historySearchMaxResults)

	for _, line := range slices.Backward(h) {
		if line == "" {
			continue
		}

		if _, dup := seen[line]; dup {
			continue
		}

		if query != "" && !fuzzy.MatchFold(query, line) {
			continue
		}

		seen[line] = struct{}{}
		suggests = append(suggests, suggest.Suggest{Text: line, Description: ""})

		if len(suggests) >= historySearchMaxResults {
			break
		}
	}

	return suggests
}

// context returns and watches over a new context
func (s *Prompt) context() context.Context {
	// ctx, cancel := context.WithCancel(context.Background())
	// go func(ctx context.Context, cancel context.CancelFunc) {
	//	sigChan := make(chan os.Signal, 1)
	//	signal.Notify(sigChan, os.Interrupt)
	//	select {
	//	case <-s.ctx.Done():
	//		cancel()
	//		return
	//	case <-sigChan:
	//		cancel()
	//		return
	//	case <-ctx.Done():
	//		return
	//	}
	// }(ctx, cancel)
	// return ctx
	return s.ctx
}
