package prompt

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/foomo/posh/pkg/command"
	"github.com/foomo/posh/pkg/env"
	"github.com/foomo/posh/pkg/log"
	"github.com/foomo/posh/pkg/prompt/check"
	"github.com/foomo/posh/pkg/prompt/flair"
	"github.com/foomo/posh/pkg/prompt/goprompt"
	"github.com/foomo/posh/pkg/prompt/history"
	"github.com/foomo/posh/pkg/readline"
	"github.com/foomo/posh/pkg/shell"
	"github.com/foomo/posh/pkg/theme"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	rl "github.com/reeflective/readline"
	"github.com/reeflective/readline/inputrc"
	"golang.org/x/sync/errgroup"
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
		filter        goprompt.Filter
		readline      *readline.Readline
		history       history.History
		historySearch bool
		commands      command.Commands
		aliases       map[string]string
		theme         *theme.Theme
		// inputRegex - split cmd into args
		promptOptions []prompt.Option
		// linePrefix is the prompt prefix for the line being edited.
		linePrefix string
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

func WithFilter(v goprompt.Filter) Option {
	return func(o *Prompt) error {
		o.filter = v
		return nil
	}
}

// WithPromptOptions configured go-prompt, which posh no longer uses for its
// interactive prompt.
//
// Deprecated: the options are ignored, Run logs a warning when any are set.
func WithPromptOptions(v ...prompt.Option) Option {
	return func(o *Prompt) error {
		o.promptOptions = v
		return nil
	}
}

// WithHistorySearch binds Ctrl+R to an incremental search of the history.
// Without it, Ctrl+R is unbound.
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
		filter:    goprompt.FilterCombined,
		check:     check.DefaultCheck,
		history:   history.NewNoop(l),
		commands:  command.Commands{},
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

	if len(s.promptOptions) > 0 {
		s.l.Warn("prompt: WithPromptOptions is no longer supported, the go-prompt options are ignored")
	}

	shell := s.newShell(histories)

	if err := s.flair(s.title); err != nil {
		return err
	}

	if err := s.check(s.ctx, s.l, s.checkers); err != nil {
		return err
	}

	// Set the terminal title, as go-prompt did.
	fmt.Fprintf(os.Stdout, "\033]2;%s\007", s.title)

	for {
		s.linePrefix = s.livePrefix()

		line, err := shell.Readline()
		if errors.Is(err, rl.ErrInterrupt) {
			// Ctrl+C discards the line.
			continue
		} else if errors.Is(err, io.EOF) {
			// Ctrl+D on an empty line.
			break
		} else if err != nil {
			return err
		}

		if strings.TrimSpace(line) == "exit" {
			break
		}

		s.execute(line)
	}

	ctx, cancel := context.WithTimeout(s.ctx, 3*time.Second)
	defer cancel()

	wg, ctx := errgroup.WithContext(ctx)

	for _, value := range s.commands {
		if v, ok := value.(command.Shutdowner); ok {
			wg.Go(func() error {
				return v.Shutdown(ctx)
			})
		}
	}

	return wg.Wait()
}

// ------------------------------------------------------------------------------------------------
// ~ Private methods
// ------------------------------------------------------------------------------------------------

// newShell returns the line editor: emacs key bindings and the user's
// ~/.inputrc (section "posh"), completion as you type, and the history loaded
// from posh's history file.
func (s *Prompt) newShell(histories []string) *rl.Shell {
	shell := rl.NewShell(inputrc.WithApp("posh"))
	for name, value := range map[string]any{
		"autocomplete":              true,
		"completion-ignore-case":    true,
		"completion-list-separator": `""`,
	} {
		if err := shell.Config.Set(name, value); err != nil {
			s.l.Debug("failed to set readline option", "name", name, "error", err)
		}
	}

	shell.Prompt.Primary(func() string { return s.linePrefix })
	shell.Completer = s.completeLine

	shell.History.Delete()
	shell.History.Add("posh", newHistorySource(histories))

	for _, keymap := range []string{"emacs", "emacs-standard", "vi-insert"} {
		binds, ok := shell.Config.Binds[keymap]
		if !ok {
			continue
		}

		// Tab selects in the menu and keeps it open, as go-prompt did.
		// Readline's default "complete" inserts the first candidate and
		// hides the menu. Bindings from ~/.inputrc are left alone.
		if bind := binds[inputrc.Unescape(`\C-i`)]; bind.Action == "" || bind.Action == "complete" {
			binds[inputrc.Unescape(`\C-i`)] = inputrc.Bind{Action: "menu-complete"}
		}

		if bind := binds[inputrc.Unescape(`\e[Z`)]; bind.Action == "" {
			binds[inputrc.Unescape(`\e[Z`)] = inputrc.Bind{Action: "menu-complete-backward"}
		}

		if !s.historySearch {
			delete(binds, inputrc.Unescape(`\C-r`))
		}
	}

	// Left and Right accept the selected candidate and move the cursor, as in
	// go-prompt, instead of moving through the menu.
	if binds, ok := shell.Config.Binds["menu-select"]; ok {
		binds[inputrc.Unescape(`\e[C`)] = inputrc.Bind{Action: "forward-char"}
		binds[inputrc.Unescape(`\e[D`)] = inputrc.Bind{Action: "backward-char"}
	}

	return shell
}

// prefixColor is the SGR foreground code of the prompt prefix: the theme's
// primary color, or cyan as before theming existed.
func (s *Prompt) prefixColor() string {
	c := goprompt.Cyan
	if s.theme != nil {
		c = s.theme.Prompt(theme.RolePrimary)
	}

	if code, ok := ansiForeground[c]; ok {
		return code
	}

	return ""
}

// ansiForeground maps go-prompt's 16 colors to SGR foreground codes.
var ansiForeground = map[goprompt.Color]string{
	goprompt.Black:     "30",
	goprompt.DarkRed:   "31",
	goprompt.DarkGreen: "32",
	goprompt.Brown:     "33",
	goprompt.DarkBlue:  "34",
	goprompt.Purple:    "35",
	goprompt.Cyan:      "36",
	goprompt.LightGray: "37",
	goprompt.DarkGray:  "90",
	goprompt.Red:       "91",
	goprompt.Green:     "92",
	goprompt.Yellow:    "93",
	goprompt.Blue:      "94",
	goprompt.Fuchsia:   "95",
	goprompt.Turquoise: "96",
	goprompt.White:     "97",
}

// livePrefix returns the colored prompt prefix, with the git HEAD when
// WithPrefixGit is set. Run builds it once per line: reading the refs takes
// tens of milliseconds in a repo with a few hundred of them.
func (s *Prompt) livePrefix() string {
	prefix := s.prefix
	if value, ok := s.gitPrefix(); ok {
		prefix = value
	}

	if code := s.prefixColor(); code != "" {
		return "\x1b[" + code + "m" + prefix + "\x1b[0m"
	}

	return prefix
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

// completeLine adapts complete to readline. Readline replaces the blank
// separated word before the cursor with the chosen candidate, and shows only
// the candidates that start with that word.
func (s *Prompt) completeLine(line []rune, cursor int) rl.Completions {
	suggests := s.complete(string(line[:cursor]))

	values := make([]rl.Completion, 0, len(suggests))
	for _, suggest := range suggests {
		values = append(values, rl.Completion{Value: suggest.Text, Description: suggest.Description})
	}

	// One candidate per row with its description, as go-prompt showed them.
	return rl.CompleteRaw(values).NoSort().DisplayList()
}

// complete returns the suggestions for the text before the cursor.
func (s *Prompt) complete(input string) []goprompt.Suggest {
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
		var suggests []goprompt.Suggest
		for key, value := range s.aliases {
			suggests = append(suggests, goprompt.Suggest{Text: key, Description: "Alias: " + value})
		}

		for _, inst := range s.Commands().List() {
			suggests = append(suggests, goprompt.Suggest{Text: inst.Name(), Description: inst.Description()})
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
