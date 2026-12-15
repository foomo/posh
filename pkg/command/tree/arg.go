package tree

import (
	"context"

	"github.com/foomo/posh/pkg/prompt/suggest"
	"github.com/foomo/posh/pkg/readline"
)

type Arg struct {
	Name        string
	Description string
	Repeat      bool
	Optional    bool
	Suggest     func(ctx context.Context, t Root, r *readline.Readline) []suggest.Suggest
}
