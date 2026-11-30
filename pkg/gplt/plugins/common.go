package plugins

import (
	"maps"
	"slices"
	"sort"
	"strings"
)

func FuncSetKey(m FuncSet) string {
	keys := make([]string, 0, len(m.funcs))

	for k := range m.funcs {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return strings.Join(keys, ",")
}

func MergeFuncSets(modules ...FuncSet) FuncSet {
	funcs := []Func{}

	for _, m := range modules {
		funcs = slices.AppendSeq(funcs, maps.Values(m.funcs))
	}

	return NewFuncSet(funcs...)
}