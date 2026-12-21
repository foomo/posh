package cache

import (
	"github.com/foomo/posh/pkg/prompt/suggest"
)

type Namespace interface {
	Get(key string, cb func() any) any
	Keys() []string
	Delete(keys ...string)
	GetSuggests(key string, cb func() any) []suggest.Suggest
}
