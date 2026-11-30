package funcs

import "github.com/codeshelldev/goplater/pkg/gplt"

type scope = string

const rootScope scope = "root"

const scopeKey gplt.ContextKey = "funcs.scope"

func scopeFrom(ctx *gplt.Context) (scope, bool) {
	s, ok := ctx.Get(scopeKey).(scope)
	return s, ok
}

func setScope(ctx *gplt.Context, s scope) {
	ctx.Set(scopeKey, s)
}