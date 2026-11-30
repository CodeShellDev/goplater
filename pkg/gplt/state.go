package gplt

import (
	"fmt"
)

type StateKey[T any] struct {
	id	string
}

func NewStateKey[T any](id string) *StateKey[T] {
	return &StateKey[T]{id: id}
}

func SetState[T any](rt *Runtime, key *StateKey[T], value T) {
	rt.state[key] = value
}

func TryGetState[T any](rt *Runtime, key *StateKey[T]) (T, bool) {
	raw, exists := rt.state[key]
	if !exists {
		var zero T
		return zero, false
	}

	return raw.(T), true
}

func GetState[T any](rt *Runtime, key *StateKey[T]) (T, error) {
	value, ok := TryGetState(rt, key)
	if !ok {
		return value, fmt.Errorf("state %q not initialized", key.id)
	}

	return value, nil
}

func GetOrInitState[T any](rt *Runtime, key *StateKey[T], init func() T) T {
	value, ok := TryGetState(rt, key)
	if !ok {
		value = init()
		SetState(rt, key, value)
	}

	return value
}