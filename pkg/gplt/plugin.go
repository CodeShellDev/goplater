package gplt

import (
	"text/template"

	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

type Plugin interface{
	ID()			string

	// may be empty
	GetFuncMap()	map[string]plugins.Func
}

type Preparer interface {
	Plugin
	Prepare(rt *Runtime, ctx *Context, root *template.Template, body string) error
}

// extend NoFuncs for hook-only plugins (will automatically return nil for GetFuncMap)
type NoFuncs struct{}

func (NoFuncs) GetFuncMap() map[string]plugins.Func {
	return nil
}

func (e *Engine) Use(plugins ...Plugin) {
	if e.ids == nil {
		e.ids = map[string]struct{}{}
	}

	for _, plugin := range plugins {
		_, dup := e.ids[plugin.ID()]
		if dup {
			continue
		}

		e.ids[plugin.ID()] = struct{}{}
		e.plugins = append(e.plugins, plugin)

		prep, isPrep := plugin.(Preparer)
		if isPrep {
			e.preparers = append(e.preparers, prep)
		}
	}
}