package store

import (
	"enigma-ecs/pkg/ecs/component"
	"reflect"
	"sync"
)

// ComponentRegistry manages the registration of component types using generics.
// It provides type-safe component registration without exposing reflect.Type directly.
type ComponentRegistry struct {
	mu               sync.Mutex
	typeRegistry     *component.TypeRegistry
	typeToComponents map[string]component.ID
	tagTypes         map[string]bool
	tagIDs           map[component.ID]struct{}
}

// NewComponentRegistry creates a new component registry.
func NewComponentRegistry(typeRegistry *component.TypeRegistry) *ComponentRegistry {
	return &ComponentRegistry{
		typeRegistry:     typeRegistry,
		typeToComponents: make(map[string]component.ID),
		tagTypes:         make(map[string]bool),
		tagIDs:           make(map[component.ID]struct{}),
	}
}

// Register registers a component type and returns its ID.
// Must be called once per component type before using it.
func Register[T any]() component.ID {
	return globalRegistry.register((*T)(nil))
}

// RegisterTag registers a tag component type and returns its ID.
// Tag components are marker-only and store no data.
func RegisterTag[T any]() component.ID {
	return globalRegistry.registerTag((*T)(nil))
}

// GetID returns the component ID for a given type.
// Returns 0 if the type is not registered.
func GetID[T any]() component.ID {
	return globalRegistry.getID((*T)(nil))
}

// IsTagID returns true if the component ID is registered as a tag component.
func IsTagID(id component.ID) bool {
	return globalRegistry.isTagByID(id)
}

// Internal registry operations
func (cr *ComponentRegistry) register(ptr interface{}) component.ID {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	if id, exists := cr.typeToComponents[key]; exists {
		if cr.tagTypes[key] {
			cr.tagIDs[id] = struct{}{}
		}
		return id
	}

	id := cr.typeRegistry.Register(t)
	cr.typeToComponents[key] = id
	if cr.tagTypes[key] {
		cr.tagIDs[id] = struct{}{}
	}
	return id
}

func (cr *ComponentRegistry) registerTag(ptr interface{}) component.ID {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	cr.tagTypes[key] = true
	if id, exists := cr.typeToComponents[key]; exists {
		cr.tagIDs[id] = struct{}{}
		cr.typeRegistry.RegisterTag(t)
		return id
	}

	id := cr.typeRegistry.RegisterTag(t)
	cr.typeToComponents[key] = id
	cr.tagIDs[id] = struct{}{}
	return id
}

func (cr *ComponentRegistry) getID(ptr interface{}) component.ID {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	if id, exists := cr.typeToComponents[key]; exists {
		return id
	}

	return 0
}

func (cr *ComponentRegistry) isTagByID(id component.ID) bool {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	_, ok := cr.tagIDs[id]
	return ok
}

// Global registry
var globalRegistry = NewComponentRegistry(component.NewTypeRegistry())

// SetGlobalRegistry replaces the global component registry.
// Useful for testing or custom initialization.
func SetGlobalRegistry(cr *ComponentRegistry) {
	globalRegistry = cr
}

// GetGlobalRegistry returns the global component registry.
func GetGlobalRegistry() *ComponentRegistry {
	return globalRegistry
}
