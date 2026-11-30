package funcs

import (
	"errors"
	"fmt"
	"strings"
	"text/template"
	"text/template/parse"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
	"github.com/codeshelldev/goplater/pkg/gplt/utils/tmplerrors"
)

var importFuncs = []plugins.Func{
	importFunc,
	importExactFunc,
}

// Tries to import a template file with func definitions.
// Optionally supply an alias for easier access.
//
// The fs resolver is only available as an internal module and does not ship with `gplt`.
//
// @param alias string?
// @param path string
// @returns error
//
// @example
//	 +{{ import "https://domain.com/functions" }}
// @output
//	 +{{ call "functions.greet" "John" }}
//
// @example
//	 +{{ import "funcs" "https://domain.com/functions" }}
// @output
//	 +{{ call "funcs.greet" "John" }}
var importFunc = plugins.NewFunc("import", importPath, importAlias)

func importPath(rt *gplt.Runtime, ctx *gplt.Context, path string) (string, error) {
	return doImport(rt, ctx, "", path, "")
}

func importAlias(rt *gplt.Runtime, ctx *gplt.Context, alias, path string) (string, error) {
	return doImport(rt, ctx, alias, path, "")
}

// Same `import`, but only imports if content matches expected SHA-256 hash.
//
// @param alias string?
// @param path string
// @param hash string?
// @returns error
//
// @example
//	 +{{ importExact "funcs" "https://domain.com/functions" "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" }}
// @output
//	 +{{ call "funcs.greet" "John" }}
var importExactFunc = plugins.NewFunc("importExact", importExactPath, importExactAlias)

func importExactPath(rt *gplt.Runtime, ctx *gplt.Context, path, hash string) (string, error) {
	return doImport(rt, ctx, "", path, hash)
}

func importExactAlias(rt *gplt.Runtime, ctx *gplt.Context, alias, path, hash string) (string, error) {
	return doImport(rt, ctx, alias, path, hash)
}

func doImport(rt *gplt.Runtime, ctx *gplt.Context, alias, path, hash string) (string, error) {
	callerScope, ok := scopeFrom(ctx)
	if !ok {
		return "", errNoScope
	}

	err := importModule(rt, ctx, callerScope, path, alias, hash)
	if err != nil {
		return "", fmt.Errorf("error importing %q: %w", path, err)
	}

	return "", nil
}

func importModule(rt *gplt.Runtime, ctx *gplt.Context, callerScope, path, aliasOverride, expectedHash string) error {
	state, err := stateOf(rt)
	if err != nil {
		return err
	}

	if state.resolverChain == nil {
		return errors.New("no resolvers configured")
	}

	resolver, err := state.resolverChain.pick(path)
	if err != nil {
		return fmt.Errorf("module %q: %w", path, err)
	}

	caller, ok := state.registry.treeOf(callerScope)
	if !ok {
		return fmt.Errorf("module %q: unknown caller scope %q", path, callerScope)
	}

	if !caller.trusted && resolver.Trusted() {
		return fmt.Errorf("module %q: untrusted code cannot import from a trusted source", path)
	}

	key, err := resolver.CleanPath(ctx, path)
	if err != nil {
		return fmt.Errorf("module %q: %w", path, err)
	}

	loaded, isLoaded := state.registry.trees[key]

	if isLoaded {
		if aliasOverride != "" && aliasOverride != loaded.alias {
			return fmt.Errorf("module %q: already imported as %q, cannot import it again as %q", path, loaded.alias, aliasOverride)
		}

		if expectedHash != "" {
			hash, _ := state.registry.hashOf(key)

			err := expectHash(expectedHash, hash)
			if err != nil {
				return fmt.Errorf("import checksum mismatch: %w", err)
			}
		}

		state.registry.allowReach(callerScope, key)
		return nil
	}

	resolved, err := state.resolverChain.loadModule(resolver, ctx, path, key, aliasOverride)
	if err != nil {
		return fmt.Errorf("module %q: %w", path, err)
	}

	if expectedHash != "" {
		err := expectHash(expectedHash, hashSource(resolved.Body))
		if err != nil {
			return fmt.Errorf("import checksum mismatch: %w", err)
		}
	}

	if resolved.Name == "" {
		return fmt.Errorf("module %q: resolver returned no alias and none was provided", path)
	}

	plugins := rt.GetEngine().Plugins()
	if !resolver.Trusted() {
		plugins = state.sandbox
	}

	t, err := rt.NewTemplate("import::" + resolved.Path, ctx, plugins)
	if err != nil {
		return err
	}

	_, err = t.Parse(resolved.Body)

	tmplErr, ok := tmplerrors.TryWrapTemplateErrorOnce(t, resolved.Body, err)
	if ok {
		err = tmplErr
	}

	if err != nil {
		return fmt.Errorf("module %q: parse error: %w", path, err)
	}

	err = validateOnlyDefines(t)
	if err != nil {
		return fmt.Errorf("module %q: %w", path, err)
	}

	sigs, err := extractSignatures(t, resolved.Name)
	if err != nil {
		return fmt.Errorf("module %q: %w", path, err)
	}

	other, conflicted := state.registry.conflict(callerScope, resolved.Name, t)
	if conflicted {
		return fmt.Errorf("module %q: %q already defined by another import, use a different alias", path, other)
	}

	state.registry.register(key, &tree{
		template: t,
		body: resolved.Body,
		trusted: resolver.Trusted(),
		alias: resolved.Name,
		signatures: sigs,
	})

	state.registry.allowReach(callerScope, key)
	
	return nil
}

func expectHash(expected, hash string) error {
	if hash != expected {
		return fmt.Errorf("expected %s, got %s", expected, hash)
	}

	return nil
}

func validateOnlyDefines(tmpl *template.Template) error {
	for _, t := range tmpl.Templates() {
		if t.Name() != tmpl.Name() {
			continue
		}

		err := onlyWhitespace(t.Root)
		if err != nil {
			return fmt.Errorf("top-level content outside define blocks: %w", err)
		}
	}

	return nil
}

func onlyWhitespace(node *parse.ListNode) error {
	if node == nil {
		return nil
	}

	for _, n := range node.Nodes {
		tn, ok := n.(*parse.TextNode)

		if !ok {
			return fmt.Errorf("found %q node", node)
		}

		if strings.TrimSpace(string(tn.Text)) != "" {
			return errors.New("found non-whitespace text")
		}
	}

	return nil
}