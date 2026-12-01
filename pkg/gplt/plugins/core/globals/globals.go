package globals

import (
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

var FuncSet = plugins.NewFuncSet(globalSetFunc, globalHasFunc, globalGetFunc)

const globalStoreID = "globalStore"

type GlobalStore = gplt.MapStore[any]

func store(rt *gplt.Runtime) gplt.StoreContainer {
	return rt.GetOrRegisterStore(globalStoreID, func() gplt.StoreContainer {
		return gplt.NewMapStore[any](globalStoreID)
	})
}

// Defines a global value with a key.
//
// @param key string
// @param value any
// @returns error
var globalSetFunc = plugins.NewFunc("globalSet", globalSet)

func globalSet(rt *gplt.Runtime, _ *gplt.Context, key string, value any) (string, error) {
	return "", SetGlobal(rt, key, value)
}

// Tries to retrieve a global value with a key.
//
// @param key string
// @returns any
// @returns error
var globalGetFunc = plugins.NewFunc("globalGet", globalGet)

func globalGet(rt *gplt.Runtime, _ *gplt.Context, key string) (any, error)	{
	return GetGlobal(rt, key)
}

// Returns whether a given global variable exists.
//
// @param key string
// @returns bool
var globalHasFunc = plugins.NewFunc("globalHas", globalHas)

func globalHas(rt *gplt.Runtime, _ *gplt.Context, key string) bool	{
	return HasGlobal(rt, key)
}

func SetGlobal(rt *gplt.Runtime, key string, value any) error {
	s := store(rt)

	s.Set(key, value)

	return nil
}

func GetGlobal(rt *gplt.Runtime, key string) (any, error) {
	s := store(rt)

	return s.Get(key)
}

func HasGlobal(rt *gplt.Runtime, key string) bool {
	s := store(rt)

	_, has := s.TryGet(key)
	return has
}