package prompt

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/c-bata/go-prompt/completer"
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
	"github.com/lithammer/fuzzysearch/fuzzy"
	"golang.org/x/sync/errgroup"
)

const (
	// historySearchPrefix marks the buffer as a history search. A single rune,
	// so one backspace removes it whole, and harmless if it ever reaches sh:
	// the line is then a comment.
	historySearchPrefix     = "#"
	historySearchMaxResults = 10
)

// historySearchSpace and historySearchSlash stand in for the completion word
// separators while searching. go-prompt replaces only the word before the
// cursor when a suggestion is accepted, so the whole search buffer must be one
// word or a query like "git st" would turn into "#git git status".
const (
	historySearchSpace = "\u00a0" // no-break space
	historySearchSlash = "\u2215" // division slash
)

var (
	historySearchEncoder = strings.NewReplacer(" ", historySearchSpace, "/", historySearchSlash)
	historySearchDecoder = strings.NewReplacer(historySearchSpace, " ", historySearchSlash, "/")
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
		// gitPrefix caches the prefix built by livePrefix for one line.
		gitPrefix struct {
			value string
			ok    bool
			fresh bool
		}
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

func WithPromptOptions(v ...prompt.Option) Option {
	return func(o *Prompt) error {
		o.promptOptions = v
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

	baseOptions := []prompt.Option{
		prompt.OptionTitle(s.title),
		prompt.OptionPrefix(s.prefix),
		prompt.OptionLivePrefix(s.livePrefix),
		prompt.OptionPrefixTextColor(prompt.Cyan),
		prompt.OptionInputTextColor(prompt.DefaultColor),
		prompt.OptionCompletionWordSeparator(completer.FilePathCompletionSeparator),
		prompt.OptionHistoryIgnoreDuplicates(),
		prompt.OptionSetExitCheckerOnInput(func(in string, breakline bool) bool {
			return breakline && in == "exit"
		}),
		prompt.OptionHistory(histories),
		// macos alt+left fix
		prompt.OptionAddASCIICodeBind(prompt.ASCIICodeBind{
			ASCIICode: []byte{0x1b, 0x62},
			Fn:        prompt.GoLeftWord,
		}),
		// macos alt+right fix
		prompt.OptionAddASCIICodeBind(prompt.ASCIICodeBind{
			ASCIICode: []byte{0x1b, 0x66},
			Fn:        prompt.GoRightWord,
		}),
	}

	if s.historySearch {
		baseOptions = append(baseOptions,
			prompt.OptionAddKeyBind(prompt.KeyBind{
				Key: prompt.ControlR,
				Fn:  s.activateHistorySearch,
			}),
			prompt.OptionAddASCIICodeBind(prompt.ASCIICodeBind{
				ASCIICode: []byte(" "),
				Fn:        s.insertHistorySearchText(" "),
			}),
			prompt.OptionAddASCIICodeBind(prompt.ASCIICodeBind{
				ASCIICode: []byte("/"),
				Fn:        s.insertHistorySearchText("/"),
			}),
		)
	}

	// Appended rather than folded into baseOptions so that an unconfigured
	// shell keeps exactly the colors it had before theming existed: with no
	// theme, not one color option changes.
	baseOptions = append(baseOptions, s.themeOptions()...)

	p := prompt.New(
		s.executeLine,
		s.complete,
		append(baseOptions, s.promptOptions...)...,
	)

	if err := s.flair(s.title); err != nil {
		return err
	}

	if err := s.check(s.ctx, s.l, s.checkers); err != nil {
		return err
	}

	p.Run()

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

// themeOptions returns the color options for the configured theme, or nothing
// at all when none is configured.
//
// go-prompt is limited to the 16 ANSI colors — its color type has no 256-color
// or truecolor path — so these are nearest-slot approximations rather than
// exact Catppuccin values. In practice that usually still lands right: a user
// running a Catppuccin terminal theme has those slots remapped already.
func (s *Prompt) themeOptions() []prompt.Option {
	if s.theme == nil {
		return nil
	}

	return []prompt.Option{
		prompt.OptionPrefixTextColor(s.theme.Prompt(theme.RolePrimary)),
		prompt.OptionInputTextColor(s.theme.Prompt(theme.RoleText)),
		prompt.OptionSuggestionTextColor(s.theme.Prompt(theme.RoleText)),
		prompt.OptionSuggestionBGColor(s.theme.Prompt(theme.RoleSurface)),
		prompt.OptionSelectedSuggestionTextColor(s.theme.Prompt(theme.RoleSurface)),
		prompt.OptionSelectedSuggestionBGColor(s.theme.Prompt(theme.RoleText)),
		prompt.OptionDescriptionTextColor(s.theme.Prompt(theme.RoleMuted)),
		prompt.OptionDescriptionBGColor(s.theme.Prompt(theme.RoleSurface)),
		prompt.OptionSelectedDescriptionTextColor(s.theme.Prompt(theme.RoleSurface)),
		prompt.OptionSelectedDescriptionBGColor(s.theme.Prompt(theme.RoleText)),
		prompt.OptionPreviewSuggestionTextColor(s.theme.Prompt(theme.RoleSuccess)),
		prompt.OptionScrollbarThumbColor(s.theme.Prompt(theme.RoleMuted)),
		prompt.OptionScrollbarBGColor(s.theme.Prompt(theme.RoleSurface)),
	}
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

// executeLine runs a line and has the next prompt read the git HEAD again,
// which the command may have changed.
func (s *Prompt) executeLine(input string) {
	s.execute(input)
	s.gitPrefix.fresh = false
}

// livePrefix returns the prefix with the git HEAD. go-prompt asks for it up to
// three times per render, and reading the refs takes about 40ms in a repo with
// a few hundred of them, so it is built once per line rather than on every key.
func (s *Prompt) livePrefix() (string, bool) {
	if !s.gitPrefix.fresh {
		s.gitPrefix.value, s.gitPrefix.ok = s.buildGitPrefix()
		s.gitPrefix.fresh = true
	}

	return s.gitPrefix.value, s.gitPrefix.ok
}

func (s *Prompt) buildGitPrefix() (string, bool) {
	if !s.prefixGit {
		return "", false
	}

	r, err := git.PlainOpenWithOptions(env.ProjectRoot(), &git.PlainOpenOptions{})
	if err != nil {
		s.l.Debug("failed to open git repository", "error", err)
		return s.prefix, false
	}

	ref, err := r.Head()
	if err != nil {
		s.l.Debug("failed to fetch HEAD", "error", err)
	}

	if ref == nil {
		return s.prefix, false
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

func (s *Prompt) execute(input string) {
	input = historySearchDecoder.Replace(input)

	// Enter without a selected suggestion runs the best match, like bash's
	// reverse-i-search, and falls back to the query as typed.
	if query, ok := strings.CutPrefix(input, historySearchPrefix); ok {
		input = query
		if matches := s.completeHistory(query); len(matches) > 0 {
			input = matches[0].Text
		}
	}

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

func (s *Prompt) complete(d prompt.Document) []prompt.Suggest {
	input := d.TextBeforeCursor()
	if input == "" {
		return nil
	}

	if s.historySearch {
		if rest, ok := strings.CutPrefix(input, historySearchPrefix); ok {
			return s.completeHistory(rest)
		}
	}

	input = s.alias(input, s.aliases)

	if err := s.readline.Parse(input); err != nil {
		s.l.Debug("failed to parse line:", err.Error())
		return nil
	}

	word := d.GetWordBeforeCursor()

	// return root completion
	if s.readline.IsModeDefault() && s.readline.Args().LenIs(0) {
		var suggests []prompt.Suggest
		for key, value := range s.aliases {
			suggests = append(suggests, prompt.Suggest{Text: key, Description: "Alias: " + value})
		}

		for _, inst := range s.Commands().List() {
			suggests = append(suggests, prompt.Suggest{Text: inst.Name(), Description: inst.Description()})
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

// activateHistorySearch turns the current line into the search query.
func (s *Prompt) activateHistorySearch(buf *prompt.Buffer) {
	text := buf.Text()
	if strings.HasPrefix(text, historySearchPrefix) {
		return
	}

	buf.CursorRight(len([]rune(buf.Document().TextAfterCursor())))
	buf.DeleteBeforeCursor(len([]rune(text)))
	buf.InsertText(historySearchPrefix+historySearchEncoder.Replace(text), false, true)
}

// insertHistorySearchText inserts v, encoded while a history search is active.
func (s *Prompt) insertHistorySearchText(v string) func(buf *prompt.Buffer) {
	return func(buf *prompt.Buffer) {
		text := v
		if strings.HasPrefix(buf.Text(), historySearchPrefix) {
			text = historySearchEncoder.Replace(v)
		}

		buf.InsertText(text, false, true)
	}
}

func (s *Prompt) completeHistory(query string) []prompt.Suggest {
	query = historySearchDecoder.Replace(query)

	h, err := s.history.Load(context.Background())
	if err != nil {
		return nil
	}

	if len(h) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(h))
	suggests := make([]prompt.Suggest, 0, historySearchMaxResults)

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
		suggests = append(suggests, prompt.Suggest{Text: line, Description: ""})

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
