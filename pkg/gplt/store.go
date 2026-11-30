package gplt

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
)

type StoreContainer interface {
	Set(key string, value any) error
	Get(key string) (any, error)
	TryGet(key string) (any, bool)
	Delete(key string) bool
	Keys() []string
}

type MapStore[Value any] struct {
	name	string
	data	map[string]Value
}

var _ StoreContainer = (*MapStore[any])(nil)

func NewMapStore[V any](name string) *MapStore[V] {
	return &MapStore[V]{name: name, data: map[string]V{}}
}

func (s *MapStore[V]) Set(key string, value any) error {
	var v V

	if value != nil {
		var ok bool

		v, ok = value.(V)
		if !ok {
			return fmt.Errorf("%s %q expects %s, got %T", s.name, key, reflect.TypeFor[V](), value)
		}
	}

	s.data[key] = v

	return nil
}

func (s *MapStore[V]) Load(key string) (V, bool) {
	v, ok := s.data[key]
	return v, ok
}

func (s *MapStore[V]) Delete(key string) bool {
	_, ok := s.data[key]
	delete(s.data, key)

	return ok
}

func (s *MapStore[V]) TryGet(key string) (any, bool) {
	value, ok := s.data[key]
	return value, ok
}

func (s *MapStore[V]) Get(key string) (any, error) {
	value, ok := s.TryGet(key)
	if !ok {
		return nil, fmt.Errorf("%s %q does not exist", s.name, key)
	}

	return value, nil
}

func (s *MapStore[V]) Keys() []string {
	return slices.Sorted(maps.Keys(s.data))
}