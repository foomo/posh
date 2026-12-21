package suggests

import (
	"fmt"

	"github.com/foomo/posh/pkg/prompt/suggest"
)

func List[T any](v []T) []suggest.Suggest {
	ret := make([]suggest.Suggest, len(v))
	for i, a := range v {
		ret[i] = suggest.Suggest{Text: fmt.Sprintf("%v", a)}
	}

	return ret
}
