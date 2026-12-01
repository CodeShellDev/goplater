package tests

import (
	"testing"
)

func TestGlobals(t *testing.T) {
	tmpl := `
		{{ globalSet "abc" 123 }}
		{{ emit "has" (globalHas "abc") }}
		{{ emit "get" (globalGet "abc") }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "has", true)
	trt.Equal(t, "get", 123)
}

func TestGlobalsBeforeSet(t *testing.T) {
	trt := tester.Collect(t, `{{ emit "has" (globalHas "nope") }}`)

	trt.Equal(t, "has", false)

	tester.ExpectErr(t, `{{ globalGet "nope" }}`, nil)
}