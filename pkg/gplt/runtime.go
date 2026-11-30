package gplt

import (
	"bytes"
	"fmt"
	"io"
	"text/template"

	"github.com/codeshelldev/goplater/pkg/gplt/utils/tmplerrors"
)

type Runtime struct {
	engine			*Engine
	engineOptions	EngineOptions
	input			Input
	store			map[string]StoreContainer
	state			map[any]any
}

type Input struct {
	Name	string
	Body	string
	Data	any
}

func newRuntime(e *Engine, options EngineOptions) *Runtime {
	return &Runtime{
		engineOptions:	options,
		engine:			e,
		store:			map[string]StoreContainer{},
		state:			map[any]any{},
	}
}

func (rt *Runtime) GetEngine() *Engine {
	return rt.engine
}

func (rt *Runtime) GetEngineOptions() EngineOptions {
	return rt.engineOptions
}

func (rt *Runtime) Input() Input {
	return rt.input
}

func (rt *Runtime) TryGetStore(id string) (StoreContainer, bool) {
	s, exists := rt.store[id]
	return s, exists
}

func (rt *Runtime) GetOrRegisterStore(id string, init func() StoreContainer) StoreContainer {
	s, ok := rt.TryGetStore(id)
	if !ok {
		s = init()
		rt.store[id] = s
	}

	return s
}

func (rt *Runtime) RegisterStore(id string, store StoreContainer) error {
	_, exists := rt.TryGetStore(id)
	if exists {
		return fmt.Errorf("store with %q already registered", id)
	}

	rt.store[id] = store

	return nil
}

func (rt *Runtime) UnregisterStore(id string) error {
	_, exists := rt.TryGetStore(id)
	if !exists {
		return fmt.Errorf("no store with %q found", id)
	}

	delete(rt.store, id)

	return nil
}

func addToFuncMap(m template.FuncMap, rt *Runtime, ctx any, plugins []Plugin) error {
	for _, p := range plugins {
		for _, f := range p.GetFuncMap() {
			handler, err := f.GetHandler(rt, ctx)

			if err != nil {
				return fmt.Errorf("func %q: %w", f.Name, err)
			}

			m[f.Name] = handler
		}
	}

	return nil
}

func (rt *Runtime) FuncMap(ctx any, plugins []Plugin) (template.FuncMap, error) {
	m := template.FuncMap{}

	err := addToFuncMap(m, rt, ctx, plugins)
	if err != nil {
		return nil, err
	}

	return m, nil
}

func (rt *Runtime) NewTemplate(name string, ctx any, plugins []Plugin) (*template.Template, error) {
	funcMap, err := rt.FuncMap(ctx, plugins)

	if err != nil {
		return nil, fmt.Errorf("could not create func map: %w", err)
	}

	t := rt.engine.NewTemplate(name, rt.engineOptions.Delims)
	t.Funcs(funcMap)

	return t, nil
}

// Render runs gplt engine on a template body with optional data and context.
// Be sure to create a new runtime for every Render(), a runtime is expected to only be a single-use object
func (rt *Runtime) Render(name, body string, data any, ctx *Context) (string, error) {
	t, err := rt.PrepareRender(name, body, data, ctx)

	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = rt.Execute(t, body, &buf, data)

	return buf.String(), err
}

// Parses the template, runs ParseFunc, ProcessFunc and then every Preparer (in the order they were registered with Use)
func (rt *Runtime) PrepareRender(name, body string, data any, ctx *Context) (*template.Template, error) {
	rt.input = Input{Name: name, Body: body, Data: data}

	tmpl, err := rt.NewTemplate(name, ctx, rt.engine.Plugins())

	if err != nil {
		return nil, err
	}

	if rt.engineOptions.ParseFunc == nil {
		rt.engineOptions.ParseFunc = func(s string, tmpl *template.Template) (string, error) {
			_, err := tmpl.Parse(s)
			return s, err
		}
	}

	parsed, err := rt.engineOptions.ParseFunc(body, tmpl)

	tmplErr, ok := tmplerrors.TryWrapTemplateErrorOnce(tmpl, parsed, err)

	if ok {
		err = tmplErr
	}

	if err != nil {
		return nil, err
	}

	if rt.engineOptions.ProcessFunc != nil {
		err = rt.engineOptions.ProcessFunc(tmpl)

		if err != nil {
			return nil, err
		}
	}

	for _, prep := range rt.engine.preparers {
		err = prep.Prepare(rt, ctx, tmpl, body)

		if err != nil {
			return nil, fmt.Errorf("prepare %q: %w", prep.ID(), err)
		}
	}

	return tmpl, nil
}

func (rt *Runtime) Execute(tmpl *template.Template, body string, wr io.Writer, data any) error {
	err := tmpl.Execute(wr, data)

	tmplErr, ok := tmplerrors.TryWrapTemplateErrorOnce(tmpl, body, err)

	if ok {
		return tmplErr
	}

	return err
}