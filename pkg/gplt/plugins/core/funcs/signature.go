package funcs

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"unicode"
)

type param struct {
	Name		string
	Optional	bool	// "opts?"
	Variadic	bool	// "...parts"
}

type signature struct {
	Name	string
	Params	[]param
}

func (s signature) Required() int {
	n := 0
	for _, p := range s.Params {
		if !p.Optional && !p.Variadic {
			n++
		}
	}
	return n
}

func (s signature) Variadic() bool {
	return len(s.Params) > 0 && s.Params[len(s.Params) - 1].Variadic
}

// max positional args, -1 if variadic
func (s signature) Max() int {
	if s.Variadic() {
		return -1
	}
	return len(s.Params)
}

// walks all defines already parsed, searches for "name(params)" pattern, re-registers that tree under plan name.
// if prefix is not empty, every define is also namespaced.
// only defines with a signature are returned (if not it is just a plain sub-template)
func extractSignatures(tmpl *template.Template, prefix string) (map[string]signature, error) {
	signatures := map[string]signature{}
	seen := map[string]string{}

	tmpls := tmpl.Templates()

	slices.SortFunc(tmpls, func(a, b *template.Template) int {
		return strings.Compare(a.Name(), b.Name())
	})

	for _, t := range tmpls {
		if t.Name() == tmpl.Name() {
			continue
		}

		base, params, ok, err := parseSignature(t.Name())
		if err != nil {
			return nil, fmt.Errorf("define %q: %w", t.Name(), err)
		}

		if !ok {
			base = t.Name()
		}

		other, clash := seen[base]
		if clash {
			return nil, fmt.Errorf("define %q: conflicts with define %q, both resolve to %q", t.Name(), other, base)
		}

		seen[base] = t.Name()

		// register under clean name (self-reference, no namespacing)
		if base != t.Name() {
			_, err := tmpl.AddParseTree(base, t.Tree)
			if err != nil {
				return nil, fmt.Errorf("define %q: %w", t.Name(), err)
			}
		}

		if ok {
			signatures[base] = signature{Name: base, Params: params}
		}

		// additionally register namespaced name (external callers)
		if prefix != "" {
			prefixed := prefix + "." + base

			_, err := tmpl.AddParseTree(prefixed, t.Tree)
			if err != nil {
				return nil, fmt.Errorf("define %q: %w", t.Name(), err)
			}

			if ok {
				signatures[prefixed] = signature{Name: prefixed, Params: params}
			}
		}
	}

	return signatures, nil
}

func parseSignature(name string) (base string, params []param, ok bool, err error) {
	open := strings.Index(name, "(")
	if open == -1 || !strings.HasSuffix(name, ")") {
		return "", nil, false, nil
	}

	base = name[:open]

	if base == "" {
		return "", nil, false, errors.New("empty define name")
	}

	if strings.ContainsFunc(base, unicode.IsSpace) {
		return "", nil, false, fmt.Errorf("define name %q must not contain whitespace", base)
	}

	params, err = splitParams(name[open + 1 : len(name) - 1])
	if err != nil {
		return "", nil, false, err
	}

	return base, params, true, nil
}

func splitParams(raw string) ([]param, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	parts := strings.Split(raw, ",")
	params := make([]param, 0, len(parts))
	seen := map[string]bool{}
	seenOptional := false

	for i, p := range parts {
		p = strings.TrimSpace(p)
		param := param{}

		// variadic
		if strings.HasPrefix(p, "...") {
			param.Variadic = true
			p = strings.TrimPrefix(p, "...")

			if i != len(parts) - 1 {
				return nil, fmt.Errorf("variadic param %q must be last", p)
			}
		}

		// optional
		if strings.HasSuffix(p, "?") {
			param.Optional = true
			p = strings.TrimSuffix(p, "?")
		}

		if p == "" {
			return nil, fmt.Errorf("empty param name")
		}

		if !isValidGoIdent(p) {
			return nil, fmt.Errorf("param %q is not a valid name (letters, digits and _ only)", p)
		}

		if seen[p] {
			return nil, fmt.Errorf("duplicate param %q", p)
		}

		seen[p] = true

		if param.Variadic && param.Optional {
			return nil, fmt.Errorf("variadic param %q is already optional", p)
		}

		if param.Optional {
			seenOptional = true
		} else if seenOptional && !param.Variadic {
			return nil, fmt.Errorf("required param %q after optional", p)
		}

		param.Name = p
		params = append(params, param)
	}

	return params, nil
}

// valid idents (.name) may only include letters, digits or _
func isValidGoIdent(s string) bool {
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r)) {
			continue
		}

		return false
	}

	return s != ""
}