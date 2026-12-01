package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	pathpkg "path"
	"strings"
	"testing"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std"
	"github.com/codeshelldev/goplater/pkg/gplt/utils/testutils"
)

// stored moduley by cleaned path
type memResolver struct {
	scheme 	string
	trusted	bool
	modules	map[string]string

	// fetch count for each module
	loads	map[string]int
}

func newMemResolver(scheme string, trusted bool, modules map[string]string) *memResolver {
	return &memResolver{scheme: scheme, trusted: trusted, modules: modules, loads: map[string]int{}}
}

func (r *memResolver) CanResolve(p string) bool {
	return strings.HasPrefix(p, r.scheme)
}

func (r *memResolver) Trusted() bool {
	return r.trusted
}

func (r *memResolver) CleanPath(_ *gplt.Context, p string) (string, error) {
	return r.scheme + strings.Trim(pathpkg.Clean(strings.TrimPrefix(p, r.scheme)), "/"), nil
}

func (r *memResolver) DeriveName(p string) (string, error) {
	return pathpkg.Base(strings.TrimPrefix(p, r.scheme)), nil
}

func (r *memResolver) Resolve(ctx *gplt.Context, p string) (string, error) {
	clean, _ := r.CleanPath(ctx, p)

	body, ok := r.modules[clean]
	if !ok {
		return "", fmt.Errorf("no module %q", clean)
	}

	r.loads[clean]++

	return body, nil
}

// root-level func, shouldn't be callable from sandboxed env
var secretFuncSet = plugins.NewFuncSet(plugins.NewFunc("secret", func(_ *gplt.Runtime, _ *gplt.Context) string {
	return "root-only"
}))

func newImportTester(opts ...funcs.Option) testutils.Tester {
	opts = append([]funcs.Option{funcs.WithSandbox(std.Bundle()...)}, opts...)

	return testutils.NewTester(append(
		append(std.Bundle(), secretFuncSet),
		
		core.Bundle(opts...)...,
	))
}

func hashOf(body string) string {
	sum := sha256.Sum256([]byte(body))

	return hex.EncodeToString(sum[:])
}

const greetLib = `
	{{ define "greet(name)" }}
		{{ return (printf "Hello %s!" .name) }}
	{{ end }}
`

func TestImport(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local))

	tmpl := `
		{{ import "local://lib" }}

		{{ emit "greet" (call "lib.greet" "John") }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "greet", "Hello John!")
}

func TestImportAlias(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local))

	tmpl := `
		{{ import "tools" "local://lib" }}

		{{ emit "greet" (call "tools.greet" "John") }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "greet", "Hello John!")

	// shouldn't work, since we are importing it with alias "tools", not with its original name "lib"
	tester.ExpectErr(t, `{{ import "tools" "local://lib" }}{{ call "lib.greet" "John" }}`, nil)
}

func TestImportNeedsQualifiedName(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local))

	tester.ExpectErr(t, `{{ import "local://lib" }}{{ call "greet" "John" }}`, nil)
}

func TestImportKeepsSignaturesApart(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{
		"local://lib": `
			{{ define "greet(name, greeting)" }}
				{{ return (printf "%s %s!" .greeting .name) }}
			{{ end }}

			{{ define "run(name)" }}
				{{ return (call "greet" .name "Hey") }}
			{{ end }}
		`,
	})
	tester := newImportTester(funcs.WithResolvers(local))

	// same func name "greet", but diff params
	tmpl := `
		{{ define "greet(name)" }}
			{{ return (printf "root:%s" .name) }}
		{{ end }}

		{{ import "local://lib" }}

		{{ emit "root" (call "greet" "John") }}
		{{ emit "lib" (call "lib.run" "John") }}
		{{ emit "libDirect" (call "lib.greet" "John" "Yo") }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "root", "root:John")
	trt.Equal(t, "lib", "Hey John!")
	trt.Equal(t, "libDirect", "Yo John!")
}

func TestImportLoadsOnce(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local))

	// basically same path (comparing cleaned paths)
	tmpl := `
		{{ import "local://lib" }}
		{{ import "local://./lib/" }}

		{{ emit "greet" (call "lib.greet" "John") }}
	`

	trt := tester.Collect(t, tmpl)

	trt.Equal(t, "greet", "Hello John!")

	if local.loads["local://lib"] != 1 {
		t.Fatalf("module fetched %d times, want 1", local.loads["local://lib"])
	}
}

func TestImportAliasMismatch(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local))

	tester.ExpectErr(t, `{{ import "a" "local://lib" }}{{ import "b" "local://lib" }}`, nil)
}

func TestImportAliasConflict(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{
		"local://a": `
			{{ define "f()" }}
				{{ return 1 }}
			{{ end }}
		`,
		"local://b": `
			{{ define "f()" }}
				{{ return 2 }}
			{{ end }}
		`,
	})

	tester := newImportTester(funcs.WithResolvers(local))

	tester.ExpectErr(t, `{{ import "x" "local://a" }}{{ import "x" "local://b" }}`, nil)

	// diff aliases are fine
	trt := tester.Collect(t, `
		{{ import "a" "local://a" }}
		{{ import "b" "local://b" }}
		{{ emit "a" (call "a.f") }}
		{{ emit "b" (call "b.f") }}
	`)

	trt.Equal(t, "a", 1)
	trt.Equal(t, "b", 2)
}

func TestImportExact(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local))

	good := fmt.Sprintf(`{{ importExact "local://lib" %q }}{{ emit "greet" (call "lib.greet" "John") }}`, hashOf(greetLib))

	trt := tester.Collect(t, good)
	trt.Equal(t, "greet", "Hello John!")

	tester.ExpectErr(t, `{{ importExact "local://lib" "deadbeef" }}`, nil)

	// despite being already loaded, we need to check hash (may have previously been imported without it)
	tester.ExpectErr(t, `{{ import "local://lib" }}{{ importExact "local://lib" "deadbeef" }}`, nil)

	loaded := fmt.Sprintf(`{{ import "local://lib" }}{{ importExact "local://lib" %q }}`, hashOf(greetLib))
	tester.Collect(t, loaded)
}

func TestImportOnlyDefines(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{
		"local://text":   `
			{{ define "f()" }}
			{{ end }}

			I am also a define, see: define "f()"! :)
		`,
		"local://action": `
			{{ define "f()" }}
			{{ end }}

			{{ print "bad stuff" }}
		`,
		"local://blank": `
			{{ define "f()" }}
				{{ return 1 }}
			{{ end }}
		`,
	})

	tester := newImportTester(funcs.WithResolvers(local))

	tester.ExpectErr(t, `{{ import "local://text" }}`, nil)
	tester.ExpectErr(t, `{{ import "local://action" }}`, nil)

	trt := tester.Collect(t, `{{ import "local://blank" }}{{ emit "f" (call "blank.f") }}`)
	trt.Equal(t, "f", 1)
}

func TestImportErrors(t *testing.T) {
	local := newMemResolver("local://", true, map[string]string{
		"local://broken": `
			{{ define "f()" }}
			{{ end
		`,
		"local://clash": `
			{{ define "f(a)" }}
			{{ end }}
			
			{{ define "f(a, b)" }}
			{{ end }}
		`,
	})

	tester := newImportTester(funcs.WithResolvers(local))

	tester.ExpectErr(t, `{{ import "local://missing" }}`, nil)	// module doesn't even exist
	tester.ExpectErr(t, `{{ import "nope://x" }}`, nil)         // invalid scheme, no compatible resolver
	tester.ExpectErr(t, `{{ import "local://broken" }}`, nil)   // parse err
	tester.ExpectErr(t, `{{ import "local://clash" }}`, nil)    // conflicting defines
}

func TestImportNotConfigured(t *testing.T) {
	tester := newImportTester()

	// no resolvers => import is disabled
	tester.ExpectErr(t, `{{ import "local://lib" }}`, nil)
}

func TestUntrustedModuleUsesSandbox(t *testing.T) {
	remote := newMemResolver("remote://", false, map[string]string{
		"remote://lib": `
			{{ define "shout(s)" }}
				{{ return (upper .s) }}
			{{ end }}
		`,
	})
	
	tester := newImportTester(funcs.WithResolvers(remote))

	// std funcs from the sandbox, plus call/return
	trt := tester.Collect(t, `
		{{ import "remote://lib" }}
		{{ emit "shout" (call "lib.shout" "hi") }}
	`)

	trt.Equal(t, "shout", "HI")
}

func TestUntrustedModuleCannotCallRootFuncs(t *testing.T) {
	remote := newMemResolver("remote://", false, map[string]string{
		"remote://evil": `{{ define "leak()" }}{{ return (secret) }}{{ end }}`,
	})

	local := newMemResolver("local://", true, map[string]string{
		"local://lib": `{{ define "leak()" }}{{ return (secret) }}{{ end }}`,
	})

	tester := newImportTester(funcs.WithResolvers(local, remote))

	// not allowed in sandbox env
	tester.ExpectErr(t, `{{ import "remote://evil" }}`, nil)

	// trusted modules may call everything
	trt := tester.Collect(t, `{{ import "local://lib" }}{{ emit "leak" (call "lib.leak") }}`)
	trt.Equal(t, "leak", "root-only")
}

func TestUntrustedCannotImportTrusted(t *testing.T) {
	remote := newMemResolver("remote://", false, map[string]string{
		"remote://evil": `{{ define "load()" }}{{ import "local://lib" }}{{ end }}`,
	})

	local := newMemResolver("local://", true, map[string]string{"local://lib": greetLib})
	tester := newImportTester(funcs.WithResolvers(local, remote))

	tester.ExpectErr(t, `{{ import "remote://evil" }}{{ call "evil.load" }}`, nil)

	if local.loads["local://lib"] != 0 {
		t.Fatalf("trusted module was fetched by untrusted code")
	}

	// do not accept trusted modules imported by untrusted,
	// even when root already did load it
	tester.ExpectErr(t, `{{ import "local://lib" }}{{ import "remote://evil" }}{{ call "evil.load" }}`, nil)
}

func TestUntrustedCanImportUntrusted(t *testing.T) {
	remote := newMemResolver("remote://", false, map[string]string{
		"remote://a": `
			{{ define "load()" }}
				{{ import "remote://b" }}
				{{ return (call "b.hello") }}
			{{ end }}
		`,
		"remote://b": `
			{{ define "hello()" }}
				{{ return "hi from b" }}
			{{ end }}
		`,
	})

	tester := newImportTester(funcs.WithResolvers(remote))

	trt := tester.Collect(t, `
		{{ import "remote://a" }}
		{{ emit "load" (call "a.load") }}
	`)

	trt.Equal(t, "load", "hi from b")
}

func TestSandboxWithoutImports(t *testing.T) {
	remote := newMemResolver("remote://", false, map[string]string{
		"remote://a": `
			{{ define "load()" }}
				{{ import "remote://b" }}
			{{ end }}
		`,
		"remote://b": `
			{{ define "hello()" }}
			{{ end }}
		`,
	})

	tester := newImportTester(funcs.WithResolvers(remote), funcs.WithSandboxImports(false))

	// import not allowed in sandbox env
	tester.ExpectErr(t, `{{ import "remote://a" }}`, nil)
}