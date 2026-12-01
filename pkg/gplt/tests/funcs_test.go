package tests

import (
	"fmt"
	"testing"

	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs"
)

func TestFuncs(t *testing.T) {
	tmpl := `
		{{ define "empty()" }}
			{{ return 1 }}
		{{ end }}

		{{ define "simple(a, b)" }}
			{{ return ( printf "%d, %d" .a .b ) }}
		{{ end }}

		{{ define "output(a, b)" }}
			{{- .a }}, {{ .b -}}
		{{ end }}

		{{ define "multiple(a, b)" }}
			{{ return .a .b }}
		{{ end }}
		
		{{ define "nested(a, b)" }}
			{{ return (call "simple" .a .b) }}
		{{ end }}

		{{ emit "empty" (call "empty") }}
		{{ emit "simple" (call "simple" 1 2) }}
		{{ emit "output" (call "output" 1 2) }}
		{{ emit "multiple" (call "multiple" 1 2) }}
		{{ emit "nested" (call "nested" 1 2) }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "empty", 1)
	trt.Equal(t, "simple", "1, 2")
	trt.Equal(t, "output", "1, 2")
	trt.Equal(t, "nested", "1, 2")
	trt.Equal(t, "multiple", []any{1, 2})
}

func TestOptionalFunc(t *testing.T) {
	tmpl := `
		{{ define "multiple(a, b?)" }}
			{{ return .a .b }}
		{{ end }}

		{{ emit "multipleA" (call "multiple" 1) }}
		{{ emit "multipleAB" (call "multiple" 1 2) }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "multipleA", []any{1, nil})
	trt.Equal(t, "multipleAB", []any{1, 2})
}

func TestVariadicFunc(t *testing.T) {
	tmpl := `
		{{ define "simple(...a)" }}
			{{ return .a }}
		{{ end }}

		{{ emit "simpleEmpty" (call "simple") }}
		{{ emit "simple1" (call "simple" 1) }}
		{{ emit "simple2" (call "simple" 1 2) }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "simpleEmpty", []any{})
	trt.Equal(t, "simple1", []any{1})
	trt.Equal(t, "simple2", []any{1, 2})
}

func TestReturns(t *testing.T) {
	tmpl := `
		{{ define "simple" }}
			{{ return "doing simple stuff" }}
		{{ end }}

		{{ define "earlyExit" }}
			{{ return "doing simple stuff" }}
			{{ emit "exit" "" }}
		{{ end }}

		{{ emit "simple" (call "simple") }}
		{{ emit "earlyExit" (call "earlyExit") }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "simple", "doing simple stuff")
	trt.Equal(t, "earlyExit", "doing simple stuff")
	trt.Unexpect(t, "exit")

	tmpl = `{{ return "naughty return" }}`

	tester.ExpectErr(t, tmpl, funcs.OutsideFuncErr)
}

func TestNestedReturn(t *testing.T) {
	tmpl := `
		{{ define "inner()" }}
			{{ return 1 }}
		{{ end }}

		{{ define "outer()" }}
			{{ return (call "inner") 2 }}
		{{ end }}

		{{ emit "outer" (call "outer") }}
	`

	trt := tester.Collect(t, tmpl)

	// inner should not overflow into outer
	trt.Equal(t, "outer", []any{1, 2})
}

func TestCallDepthLimit(t *testing.T) {
	tmpl := `
		{{ define "loop()" }}
			{{ return (call "loop") }}
		{{ end }}

		{{ call "loop" }}
	`

	// should fail instead of overflowing the stack
	tester.ExpectErr(t, tmpl, nil)
}

func TestCallArgs(t *testing.T) {
	define := `
		{{ define "f(a)" }}
			{{ return .a }}
		{{ end }}
	`

	// missing args
	tester.ExpectErr(t, define + `{{ call "f" }}`, nil)

	// too many args
	tester.ExpectErr(t, define + `{{ call "f" 1 2 }}`, nil)

	// undefined
	tester.ExpectErr(t, `{{ call "nope" }}`, nil)
}

func TestConflictingDefines(t *testing.T) {
	tmplA := `
		{{ define "f(a)" }}
		{{ end }}
		
		{{ define "f(a, b)" }}
		{{ end }}
	`

	tmplB := `
		{{ define "f" }}
		{{ end }}
		
		{{ define "f(b)" }}
		{{ end }}
	`

	tester.ExpectErr(t, tmplA, nil)
	tester.ExpectErr(t, tmplB, nil)
}

func TestInvalidSignatures(t *testing.T) {
	names := []string{
		"f(a-b)",		// invalid param separator `-`
		"f(a, a)",		// duplicate
		"f(a?, b)",		// optional must be last
		"f(...a, b)",	// variadic must be last
		"f(...a?)",		// variadic cannot be optional too (it kind of already is)
		"f(a,)",		// malformed
		" f(a)",		// leading whitespcae
		"f (a)",		// whitespace before params
		"(a)",			// missing func name
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			tester.ExpectErr(t, fmt.Sprintf(`{{ define %q }}{{ end }}`, name), nil)
		})
	}
}