package funcs

import (
	"errors"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

var (
	OutsideFuncErr	= errors.New(`only callable within a "call"-invoked function body`)
	ReturnExitErr	= errors.New("return exit (you should not see this message)")
)

func mustCallFrame(ctx *gplt.Context) (callFrame, error) {
	fc, ok := ctx.Get(callFrameKey).(callFrame)
	
	if !ok {
		return callFrame{}, OutsideFuncErr
	}

	return fc, nil
}

// Sets output value(s).
//
// @param values []any?
//
// @example
//	 +{{ return "a" "b" 1 2 }}
// @example
//	 +{{ return (list "3" "4" "5") }}
var returnFunc = plugins.NewFunc("return", returnFn, returnEmptyFn)

func returnFn(rt *gplt.Runtime, ctx *gplt.Context, values ...any) (string, error) {
	frame, err := mustCallFrame(ctx)
	if err != nil {
		return "", err
	}

	state, err := stateOf(rt)
	if err != nil {
		return "", err
	}

	state.outputs[frame.callerID] = values

	return "", ReturnExitErr
}

func returnEmptyFn(rt *gplt.Runtime, ctx *gplt.Context) (string, error) {
	frame, err := mustCallFrame(ctx)
	if err != nil {
		return "", err
	}

	state, err := stateOf(rt)
	if err != nil {
		return "", err
	}

	state.outputs[frame.callerID] = []any{""}

	return "", ReturnExitErr
}

// Returns current outputs.
//
// @returns []any
var getOutputsFunc = plugins.NewFunc("getOutputs", getOutputs)

func getOutputs(rt *gplt.Runtime, ctx *gplt.Context) ([]any, error) {
	frame, err := mustCallFrame(ctx)
	if err != nil {
		return nil, err
	}

	state, err := stateOf(rt)
	if err != nil {
		return nil, err
	}

	return state.outputs[frame.callerID], nil
}