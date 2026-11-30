package template

import (
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

var FuncSet = plugins.NewFuncSet(getTemplateFunc)

var getTemplateFunc = plugins.NewFunc("getTemplate", getTemplate)

func getTemplate(rt *gplt.Runtime, context *gplt.Context) gplt.Input {
	return rt.Input()
}