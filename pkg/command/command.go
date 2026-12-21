package command

import (
	"context"

	"github.com/foomo/posh/pkg/prompt/suggest"
	"github.com/foomo/posh/pkg/readline"
)

type (
	Command interface {
		Name() string
		Description() string
		Execute(ctx context.Context, r *readline.Readline) error
	}
	Helper interface {
		Help(ctx context.Context, r *readline.Readline) string
	}
	Shutdowner interface {
		Shutdown(ctx context.Context) error
	}
	Validator interface {
		Validate(ctx context.Context, r *readline.Readline) error
	}
	Completer interface {
		Complete(ctx context.Context, r *readline.Readline) []suggest.Suggest
	}
	FlagCompleter interface {
		CompleteFlags(ctx context.Context, r *readline.Readline) []suggest.Suggest
	}
	ArgumentCompleter interface {
		CompleteArguments(ctx context.Context, r *readline.Readline) []suggest.Suggest
	}
	PassThroughFlagsCompleter interface {
		CompletePassTroughFlags(ctx context.Context, r *readline.Readline) []suggest.Suggest
	}
	AdditionalArgsCompleter interface {
		CompleteAdditionalArgs(ctx context.Context, r *readline.Readline) []suggest.Suggest
	}
)
