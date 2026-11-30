package funcs

import (
	"text/template"

	"github.com/codeshelldev/goplater/pkg/gplt"
)

type state struct {
	registry		*registry
	resolverChain	*resolverChain
	sandbox			[]gplt.Plugin
	outputs			map[string][]any
}

var stateID = "funcs.state"

var stateKey = gplt.NewStateKey[*state](stateID)

func stateOf(rt *gplt.Runtime) (*state, error) {
	return gplt.GetState(rt, stateKey)
}

func (p *FuncsPlugin) Prepare(rt *gplt.Runtime, ctx *gplt.Context, root *template.Template, body string) error {
	sigs, err := extractSignatures(root, "")
	if err != nil {
		return err
	}

	gplt.SetState(rt, stateKey, &state{
		registry:		newRegistry(root, body, sigs),
		resolverChain:	p.resolverChain,
		sandbox:		p.sandboxPlugins(),
		outputs:		map[string][]any{},
	})

	setScope(ctx, rootScope)

	return nil
}