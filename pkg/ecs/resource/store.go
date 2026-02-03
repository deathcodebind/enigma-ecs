package resource

import (
	"enigma-ecs/pkg/ecs/types"
	"reflect"
	"sync/atomic"
)

// Store stores singleton resources by type ID.
type Store struct {
	registry   *Registry
	resources  atomic.Pointer[map[ID]interface{}]
	changeTick atomic.Uint64
}

// NewStore creates a new resource store.
func NewStore(registry *Registry) *Store {
	if registry == nil {
		registry = globalRegistry
	}
	data := make(map[ID]interface{})
	st := &Store{registry: registry}
	st.resources.Store(&data)
	return st
}

// Set sets a resource value using generics.
func Set[T any](s *Store, value T, tick types.Tick) bool {
	id := GlobalGetID[T]()
	if id == 0 {
		return false
	}
	return s.setByID(id, value, tick)
}

// Get retrieves a resource value using generics.
func Get[T any](s *Store) (T, bool) {
	var zero T
	id := GlobalGetID[T]()
	if id == 0 {
		return zero, false
	}

	current := s.resources.Load()
	value, ok := (*current)[id]
	if !ok {
		return zero, false
	}

	res, ok := value.(T)
	return res, ok
}

// Has checks if a resource exists.
func Has[T any](s *Store) bool {
	id := GlobalGetID[T]()
	if id == 0 {
		return false
	}

	current := s.resources.Load()
	_, ok := (*current)[id]
	return ok
}

// Remove removes a resource by type.
func Remove[T any](s *Store, tick types.Tick) bool {
	id := GlobalGetID[T]()
	if id == 0 {
		return false
	}
	return s.removeByID(id, tick)
}

// GetChangeTick returns the tick when resources last changed.
func (s *Store) GetChangeTick() types.Tick {
	return types.Tick(s.changeTick.Load())
}

func (s *Store) setByID(id ID, value interface{}, tick types.Tick) bool {
	for {
		current := s.resources.Load()
		newMap := make(map[ID]interface{}, len(*current)+1)
		for k, v := range *current {
			newMap[k] = v
		}
		newMap[id] = value

		if s.resources.CompareAndSwap(current, &newMap) {
			s.changeTick.Store(uint64(tick))
			return true
		}
	}
}

func (s *Store) removeByID(id ID, tick types.Tick) bool {
	for {
		current := s.resources.Load()
		if _, ok := (*current)[id]; !ok {
			return false
		}

		newMap := make(map[ID]interface{}, len(*current)-1)
		for k, v := range *current {
			if k != id {
				newMap[k] = v
			}
		}

		if s.resources.CompareAndSwap(current, &newMap) {
			s.changeTick.Store(uint64(tick))
			return true
		}
	}
}

// SetByReflection sets a resource using reflection to determine the type
func (s *Store) SetByReflection(value interface{}, tick types.Tick) bool {
	t := reflect.TypeOf(value)
	
	// Use the registry to get or register the type
	s.registry.mu.Lock()
	key := t.String()
	id, exists := s.registry.typeToID[key]
	if !exists {
		id = s.registry.typeRegistry.Register(t)
		s.registry.typeToID[key] = id
	}
	s.registry.mu.Unlock()
	
	return s.setByID(id, value, tick)
}
