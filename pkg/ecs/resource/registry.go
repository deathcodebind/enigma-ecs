package resource

import (
	"reflect"
	"sync"
)

// Registry manages resource type registration.
type Registry struct {
	mu           sync.Mutex
	typeRegistry *TypeRegistry
	typeToID     map[string]ID
}

// NewRegistry creates a new resource registry.
func NewRegistry(typeRegistry *TypeRegistry) *Registry {
	return &Registry{
		typeRegistry: typeRegistry,
		typeToID:     make(map[string]ID),
	}
}

// Register registers a resource type and returns its ID.
func (r *Registry) Register(ptr interface{}) ID {
	r.mu.Lock()
	defer r.mu.Unlock()

	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	if id, exists := r.typeToID[key]; exists {
		return id
	}

	id := r.typeRegistry.Register(t)
	r.typeToID[key] = id
	return id
}

// GetID returns the resource ID for a given type.
func (r *Registry) GetID(ptr interface{}) ID {
	r.mu.Lock()
	defer r.mu.Unlock()

	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	if id, exists := r.typeToID[key]; exists {
		return id
	}
	return 0
}

// Global registry for convenience functions
var globalRegistry *Registry

// SetGlobalRegistry sets the global resource registry.
func SetGlobalRegistry(reg *Registry) {
	globalRegistry = reg
}

// GetGlobalRegistry returns the global resource registry.
func GetGlobalRegistry() *Registry {
	return globalRegistry
}

// GlobalRegister is a convenience function that uses the global registry.
func GlobalRegister[T any]() ID {
	if globalRegistry == nil {
		return 0
	}
	return globalRegistry.Register((*T)(nil))
}

// GlobalGetID is a convenience function that uses the global registry.
func GlobalGetID[T any]() ID {
	if globalRegistry == nil {
		return 0
	}
	return globalRegistry.GetID((*T)(nil))
}
