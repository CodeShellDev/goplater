package funcs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/codeshelldev/goplater/pkg/gplt"
)

type Resolver interface {
	CanResolve(path string) bool
	Resolve(ctx *gplt.Context, path string) (string, error)
	DeriveName(path string) (string, error)
	CleanPath(ctx *gplt.Context, path string) (string, error)
	Trusted() bool
}

type resolvedModule struct {
	Body		string
	Path		string
	Name		string
}

type resolverChain struct {
	resolvers	[]Resolver
}

const IMPORT_FILE_EXTENSION = "gplt"

func newResolverChain(resolvers ...Resolver) *resolverChain {
	return &resolverChain{resolvers: resolvers}
}

func (c *resolverChain) Add(r Resolver) {
	c.resolvers = append(c.resolvers, r)
}

func hashSource(source string) string {
	sum := sha256.Sum256([]byte(source))
	hash := hex.EncodeToString(sum[:])

	return hash
}

func (c *resolverChain) pick(path string) (Resolver, error) {
	for _, r := range c.resolvers {
		if r.CanResolve(path) {
			return r, nil
		}
	}

	return nil, fmt.Errorf("no resolver found for %q", path)
}

func (c *resolverChain) cleanPath(ctx *gplt.Context, path string) (string, error) {
	r, err := c.pick(path)
	if err != nil {
		return "", err
	}

	return r.CleanPath(ctx, path)
}

func (c *resolverChain) loadModule(r Resolver, ctx *gplt.Context, path, key, aliasOverride string) (resolvedModule, error) {
	body, err := r.Resolve(ctx, path)
	if err != nil {
		return resolvedModule{}, err
	}

	name := aliasOverride
	if name == "" {
		name, err = r.DeriveName(path)
		if err != nil {
			return resolvedModule{}, err
		}
	}

	return resolvedModule{Body: body, Path: key, Name: name}, nil
}