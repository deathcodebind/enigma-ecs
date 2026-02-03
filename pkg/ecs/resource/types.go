package resource

import "reflect"

// ID uniquely identifies a resource type within the system.
type ID uint64

// TypeRegistry maintains a mapping between resource types and their IDs.
type TypeRegistry struct {
	typeToID map[string]ID
	idToType map[ID]reflect.Type
	nextID   ID
}

// NewTypeRegistry creates a new resource type registry.
func NewTypeRegistry() *TypeRegistry {
	return &TypeRegistry{
		typeToID: make(map[string]ID),
		idToType: make(map[ID]reflect.Type),
		nextID:   1,
	}
}

// Register registers a new resource type and returns its ID.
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

// GetID returns the ID for a resource type, or 0 if not registered.
func (tr *TypeRegistry) GetID(t reflect.Type) ID {
	if id, exists := tr.typeToID[t.String()]; exists {
		return id
	}
	return 0
}

// GetType returns the reflect.Type for a resource ID, or nil if not found.
func (tr *TypeRegistry) GetType(id ID) reflect.Type {
	return tr.idToType[id]
}
