package component

import "reflect"

// Component is the interface that all components must implement.
// Components are data containers attached to entities.
type Component interface {
	// ComponentType returns the reflect.Type of this component for identification.
	ComponentType() reflect.Type
}

// ID uniquely identifies a component type within the system.
// It's typically computed as a hash of the component's reflect.Type.
type ID uint64

// TypeRegistry maintains a mapping between component types and their IDs.
type TypeRegistry struct {
	typeToID map[string]ID
	idToType map[ID]reflect.Type
	nextID   ID
	tagIDs   map[ID]struct{}
}

// NewTypeRegistry creates a new component type registry.
func NewTypeRegistry() *TypeRegistry {
	return &TypeRegistry{
		typeToID: make(map[string]ID),
		idToType: make(map[ID]reflect.Type),
		nextID:   1,
		tagIDs:   make(map[ID]struct{}),
	}
}

// Register registers a new component type and returns its ID.
// Returns the same ID if the type is already registered.
func (tr *TypeRegistry) Register(t reflect.Type) ID {
	key := t.String()
	if id, exists := tr.typeToID[key]; exists {
		return id
	}

	id := tr.nextID
	tr.nextID++
	tr.typeToID[key] = id
	tr.idToType[id] = t
	return id
}

// RegisterTag registers a tag component type and returns its ID.
// Tag components are marker-only and store no data.
func (tr *TypeRegistry) RegisterTag(t reflect.Type) ID {
	id := tr.Register(t)
	tr.tagIDs[id] = struct{}{}
	return id
}

// GetID returns the ID for a component type, or 0 if not registered.
func (tr *TypeRegistry) GetID(t reflect.Type) ID {
	if id, exists := tr.typeToID[t.String()]; exists {
		return id
	}
	return 0
}

// GetType returns the reflect.Type for a component ID, or nil if not found.
func (tr *TypeRegistry) GetType(id ID) reflect.Type {
	return tr.idToType[id]
}

// IsTag returns true if the given component ID is a tag component.
func (tr *TypeRegistry) IsTag(id ID) bool {
	_, ok := tr.tagIDs[id]
	return ok
}
