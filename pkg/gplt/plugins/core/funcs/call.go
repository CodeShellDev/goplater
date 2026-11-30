package funcs

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
	"github.com/codeshelldev/goplater/pkg/gplt/utils/tmplerrors"
	"github.com/google/uuid"
)

const MAX_CALL_DEPTH = 100

var (
	errCallDepth	= fmt.Errorf("max call deptch of %d exceeded (cycle?)", MAX_CALL_DEPTH)
	errNoScope		= fmt.Errorf("not inside a rendered template")
)

type callFrame struct {
	callerID	string
	name		string
	depth		int
}

const callFrameKey gplt.ContextKey = "funcs.callFrame"

func callFrameFrom(ctx *gplt.Context) (callFrame, bool) {
	f, ok := ctx.Get(callFrameKey).(callFrame)
	return f, ok
}

// Calls a func by name with args, optionally with a namespace handle.
// Fails if func is not accessible, undefined or has no signature.
//
// Args are bound to the params of the func signature:
//	 - `name`: required, call fails if missing
//	 - `name?`: optional (end only), `nil` if not given
//	 - `...name`: variadic (last only), a slice of all remaining args
//
// Too many args fail unless the last param is variadic.
//
// Result:
//	 - `return` not called (or called with no values): captured template output
//	 - `return` with one value: that value
//	 - `return` with multiple values: a slice of all values
//
// @param name string
// @param args []any
// @returns any
// @returns error
//
// @example
//	 +{{ define "greet(name)" }}
//		 +{{ echo (printf "Hello %s!" .name) }}
//	 +{{ end }}
//
//	 +{{ call "greet" "John" }}
// @output
//	 Hello John!
//
// @example
//	 +{{ define "greet(name)" }}
//		 Hello +{{ .name }}!
//	 +{{ end }}
//
//	 +{{ output := call "greet" "John" }}
//	 +{{ echo $output }}
// @output
//	 Hello John!
//
// @example
//	 +{{ define "greet(name)" }}
//		 +{{ return (printf "Hello %s!" .name) }}
//	 +{{ end }}
//
//	 +{{ output := call "greet" "John" }}
//	 +{{ echo $output }}
// @output
//	 Hello John!
var callFunc = plugins.NewFunc("call", callFn)

func callFn(rt *gplt.Runtime, ctx *gplt.Context, name string, args ...any) (any, error) {
	output, err := call(rt, ctx, name, args...)

	if err != nil {
		if errors.Is(err, errCallDepth) {
			return nil, err
		}

		return nil, fmt.Errorf("could not call %q: %w", name, err)
	}

	return output, nil
}

func call(rt *gplt.Runtime, ctx *gplt.Context, name string, args ...any) (any, error) {
	state, err := stateOf(rt)
	if err != nil {
		return nil, err
	}

	callerScope, ok := scopeFrom(ctx)
	if !ok {
		return nil, errNoScope
	}

	previous, hasPrevious := callFrameFrom(ctx)

	depth := 1
	if hasPrevious {
		depth = previous.depth + 1
	}

	if depth > MAX_CALL_DEPTH {
		return nil, errCallDepth
	}

	target, found := state.registry.lookup(callerScope, name)
	if !found {
		return nil, fmt.Errorf("function %q is not defined or not accessible", name)
	}

	data, err := bindParams(target.signature, args)
	if err != nil {
		return nil, err
	}

	callerID := uuid.NewString()

	ctx.Set(callFrameKey, callFrame{callerID: callerID, name: name, depth: depth})
	setScope(ctx, state.registry.scopeOf(target.template))

	defer func() {
		if hasPrevious {
			ctx.Set(callFrameKey, previous)
		} else {
			ctx.Delete(callFrameKey)
		}

		setScope(ctx, callerScope)

		delete(state.outputs, callerID)
	}()

	var buf bytes.Buffer

	err = target.template.Execute(&buf, data)

	// the ReturnExitErr exists to make the func stop early
	if err != nil && !errors.Is(err, ReturnExitErr) {
		tmplErr, ok := tmplerrors.TryWrapTemplateErrorOnce(target.template, target.body, err)

		if ok {
			err = tmplErr
		}
		
		return nil, err
	}
	
	outputs := state.outputs[callerID]

	switch len(outputs) {
	case 0:
		return buf.String(), nil
	case 1:
		return outputs[0], nil
	default:
		return outputs, nil
	}
}

func bindParams(sig signature, args []any) (map[string]any, error) {
	if len(args) < sig.Required() {
		return nil, fmt.Errorf("missing argument %q", sig.Params[len(args)].Name)
	}

	max := sig.Max()
	if max >= 0 && len(args) > max {
		return nil, fmt.Errorf("too many arguments: takes %d, got %d", max, len(args))
	}

	data := make(map[string]any, len(sig.Params))

	for i, p := range sig.Params {
		switch {
		case p.Variadic:
			rest := []any{}
			if i < len(args) {
				rest = append(rest, args[i:]...)
			}
			data[p.Name] = rest
		case i < len(args):
			data[p.Name] = args[i]
		default:
			// always present as a key, but nil (allows for checking if set)
			data[p.Name] = nil
		}
	}

	return data, nil
}