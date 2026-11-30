package test

import (
	"fmt"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

const testStoreID = "testStore"

type Entry struct {
	Label string
	Value any
}

type TestStore struct {
	entries []Entry
	byLabel map[string]any
}

var _ gplt.StoreContainer = (*TestStore)(nil)

func NewStore() *TestStore {
	return &TestStore{byLabel: map[string]any{}}
}

func (s *TestStore) Set(label string, value any) error {
	s.entries = append(s.entries, Entry{label, value})

	if label != "" {
		s.byLabel[label] = value
	}

	return nil
}

func (s *TestStore) Get(label string) (any, error) {
	v, ok := s.TryGet(label)
	if !ok {
		return nil, fmt.Errorf("no emit with label %q", label)
	}

	return v, nil
}

func (s *TestStore) TryGet(label string) (any, bool) {
	value, ok := s.byLabel[label]
	return value, ok
}

func (s *TestStore) Delete(label string) bool {
	_, ok := s.byLabel[label]
	if !ok {
		return false
	}

	delete(s.byLabel, label)
	return true
}

func (s *TestStore) Keys() []string {
	keys := make([]string, 0, len(s.byLabel))

	for k := range s.byLabel {
		keys = append(keys, k)
	}

	return keys
}

func (s *TestStore) Entries() []Entry {
	return append([]Entry(nil), s.entries...)
}

func GetResults(rt *gplt.Runtime) (*TestStore, bool) {
	raw, ok := rt.TryGetStore(testStoreID)
	if !ok {
		return nil, false
	}

	return raw.(*TestStore), true
}

var FuncSet = plugins.NewFuncSet(emitFunc)

// Records a value, optionally with a label.
//
// Not bundled with goplater, used internally for unit and integration tests.
//
// @param label string?
// @param value any
// @returns error
var emitFunc = plugins.NewFunc("emit", emitValue, emitLabeled)

func emitValue(rt *gplt.Runtime, _ *gplt.Context, value any) (string, error) {
	return emitLabeled(rt, nil, "", value)
}

func emitLabeled(rt *gplt.Runtime, _ *gplt.Context, label string, value any) (string, error) {
	s := rt.GetOrRegisterStore(testStoreID, func() gplt.StoreContainer {
		return NewStore()
	})

	s.Set(label, value)

	return "", nil
}