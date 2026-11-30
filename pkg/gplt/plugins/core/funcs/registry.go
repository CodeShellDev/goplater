package funcs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"text/template"
)

var errModuleNotFound = errors.New("module not found")

type tree struct {
	template	*template.Template
	body		string
	trusted		bool
	alias		string

	// signatures are stored per tree
	signatures	map[string]signature
}

type target struct {
	template	*template.Template
	body		string

	// may be empty
	signature	signature
}

func (t *tree) target(name string) (target, bool) {
	tmpl := t.template.Lookup(name)

	if tmpl == nil {
		return target{}, false
	}

	return target{template: tmpl, body: t.body, signature: t.signatures[name]}, true
}

type registry struct {
	root		*tree
	trees		map[string]*tree			// import name -> tree
	reachable	map[string]map[string]bool	// owner scope -> import paths it is allowed to call into
}

func newRegistry(root *template.Template, body string, sigs map[string]signature) *registry {
	if sigs == nil {
		sigs = map[string]signature{}
	}

	return &registry{
		root:		&tree{template: root, body: body, trusted: true, signatures: sigs},
		trees:		map[string]*tree{},
		reachable:	map[string]map[string]bool{rootScope: {}},
	}
}

func (r *registry) treeOf(scopeName string) (*tree, bool) {
	if scopeName == rootScope {
		return r.root, true
	}

	t, ok := r.trees[scopeName]
	return t, ok
}

func (r *registry) register(path string, t *tree) {
	r.trees[path] = t
}

func (r *registry) allowReach(callerScope, name string) {
	if r.reachable[callerScope] == nil {
		r.reachable[callerScope] = map[string]bool{}
	}

	r.reachable[callerScope][name] = true
}

func (r *registry) hashOf(path string) (string, error) {
	t, exists := r.trees[path]

	if !exists {
		return "", errModuleNotFound
	}

	sum := sha256.Sum256([]byte(t.body))
	hash := hex.EncodeToString(sum[:])

	return hash, nil
}

// finds name, restriced by what callerScope is allowed to see
// its own tree first, then search through imports
func (r *registry) lookup(callerScope, name string) (target, bool) {
	own, ok := r.treeOf(callerScope)

	if ok {
		target, found := own.target(name)

		if found {
			return target, true
		}
	}

	for imported := range r.reachable[callerScope] {
		entry, exists := r.trees[imported]

		if !exists {
			continue
		}

		// external must use fq "alias.name" form
		// prevents bare-name collisions between unrelated imports
		if !isNamespaced(name, entry.alias) {
			continue
		}

		target, found := entry.target(name)
		if found {
			return target, true
		}
	}

	return target{}, false
}

// looks up the tree scope of a template
func (r *registry) scopeOf(tmpl *template.Template) scope {
	if r.root.template.Lookup(tmpl.Name()) == tmpl {
		return rootScope
	}

	for path, e := range r.trees {
		if e.template.Lookup(tmpl.Name()) == tmpl {
			return path
		}
	}

	return "unknown"
}

func isNamespaced(name, alias string) bool {
	return strings.HasPrefix(name, alias + ".")
}

// checks incoming (about to be imported as alias) against what callerScope already reached,
// returns the name of the first (alphabetical) conflicting template
func (r *registry) conflict(callerScope, alias string, incoming *template.Template) (string, bool) {
	var names []string

	for _, t := range incoming.Templates() {
		if isNamespaced(t.Name(), alias) {
			names = append(names, t.Name())
		}
	}

	slices.Sort(names)

	for _, name := range names {
		for imported := range r.reachable[callerScope] {
			entry, exists := r.trees[imported]

			if exists && entry.alias == alias && entry.template.Lookup(name) != nil {
				return name, true
			}
		}
	}

	return "", false
}