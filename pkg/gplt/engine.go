package gplt

import (
	"text/template"

	"github.com/codeshelldev/goplater/pkg/gplt/types"
)

type Engine struct {
	plugins		[]Plugin
	preparers	[]Preparer
	ids			map[string]struct{}
}

type EngineOptions struct {
	Delims		types.Delims
	ProcessFunc	func(tmpl *template.Template) error
	ParseFunc	func(body string, tmpl *template.Template) (string, error)
}

func NewEngine() *Engine { 
	return &Engine{} 
}

func (e *Engine) NewTemplate(name string, delims types.Delims) *template.Template {
	t := template.New(name)

	t.Delims(delims.Left, delims.Right)

	return t
}

func (e *Engine) Plugins() []Plugin {
	return e.plugins
}

func (e *Engine) NewRuntime(options EngineOptions) *Runtime {
	return newRuntime(e, options)
}

func (e *Engine) Execute(name, body string, data any, options EngineOptions, ctx *Context) (string, error) {
	return e.NewRuntime(options).Render(name, body, data, ctx)
}