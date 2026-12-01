package funcs

import (
	"slices"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

const pluginID = "funcs"

type FuncsPlugin struct {
	resolverChain	*resolverChain
	sandbox			[]gplt.Plugin
	sandboxImports	bool
	core			plugins.FuncSet // call, return, ...
	imports			plugins.FuncSet // import
	funcSet			plugins.FuncSet // core + imports, available to root
}

var (
	_ gplt.Plugin		= (*FuncsPlugin)(nil)
	_ gplt.Preparer		= (*FuncsPlugin)(nil)
)

type Option func(*FuncsPlugin)

var funcFuncs = []plugins.Func{
	callFunc, 

	returnFunc, 
	getOutputsFunc,
}

func WithSandbox(plugins ...gplt.Plugin) Option {
	return func(p *FuncsPlugin) {
		p.sandbox = append(p.sandbox, plugins...)
	}
}

// allow untrusted modules to import? (true by default)
func WithSandboxImports(allow bool) Option {
	return func(p *FuncsPlugin) {
		p.sandboxImports = allow
	}
}

func WithResolvers(resolvers ...Resolver) Option {
	return func(p *FuncsPlugin) {
		if p.resolverChain == nil {
			p.resolverChain = newResolverChain()
		}

		p.resolverChain.resolvers = append(p.resolverChain.resolvers, resolvers...)
	}
}

func New(opts ...Option) *FuncsPlugin {
	p := &FuncsPlugin{sandboxImports: true}

	for _, opt := range opts {
		opt(p)
	}

	p.core = plugins.NewFuncSet(funcFuncs...)
	p.funcSet = p.core

	if p.hasImports() {
		p.imports = plugins.NewFuncSet(importFuncs...)
		p.funcSet = plugins.MergeFuncSets(p.core, p.imports)
	}

	return p
}

func (p *FuncsPlugin) ID() string {
	return pluginID
}

func (p *FuncsPlugin) GetFuncMap() map[string]plugins.Func {
	return p.funcSet.GetFuncMap() 
}

func (p *FuncsPlugin) hasImports() bool {
	return p.resolverChain != nil && len(p.resolverChain.resolvers) > 0
}

func (p *FuncsPlugin) sandboxPlugins() []gplt.Plugin {
	out := slices.Clone(p.sandbox)
	out = append(out, p.core)

	if p.hasImports() && p.sandboxImports {
		out = append(out, p.imports)
	}

	return out
}