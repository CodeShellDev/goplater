package core

import (
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/globals"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/template"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/types"
)

func Bundle(opts ...funcs.Option) []gplt.Plugin {
	return []gplt.Plugin{
		globals.FuncSet,
		template.FuncSet,
		types.FuncSet,
		funcs.New(opts...),
	}
}