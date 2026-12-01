package template

import (
	"github.com/codeshelldev/goplater/internals/template/context"
	gplugin "github.com/codeshelldev/goplater/internals/template/plugin"
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs/resolvers"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/ext/html"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/ext/markdown"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/ext/yaml"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std"
)

// share resolver for shared cache
var httpResolver = resolvers.NewHttpResolver()

func Render(content string, tmplContext *context.TemplateContext) (string, error) {
	normalized := content

	tmplStr, err := templateStr(normalized, tmplContext)

	return tmplStr, err
}

func templateStr(input string, tmplContext *context.TemplateContext) (string, error) {
	e := gplt.NewEngine()

	e.Use(gplugin.FuncSet)
	e.Use(yaml.FuncSet, html.FuncSet, markdown.FuncSet)

	e.Use(std.Bundle()...)
	e.Use(std.BundlePrivileged()...)

	e.Use(
		core.Bundle(
			funcs.WithResolvers(gplugin.NewFsResolver(), httpResolver),
			funcs.WithSandbox(std.Bundle()...),
		)...,
	)
	
	ctx := &gplt.Context{}
	ctx.Set(context.TemplateContextKey, tmplContext)

	output, err := e.Execute(tmplContext.Shared.Path, input, nil, gplt.EngineOptions{
		Delims: DELIMS,
		ParseFunc: parseFunc(tmplContext),
		ProcessFunc: transformFunc(tmplContext),
	}, ctx)

	return output, err
}