package store

import (
	"enigma-ecs/pkg/ecs/archetype"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/types"
)

// Store provides a type-safe interface for component storage operations.
// It wraps ArchetypeStorage and provides generic access patterns.
type Store struct {
	arcStorage *archetype.ArchetypeStorage
	registry   *ComponentRegistry
}

// NewStore creates a new Store with the given ArchetypeStorage and ComponentRegistry.
func NewStore(arcStorage *archetype.ArchetypeStorage, registry *ComponentRegistry) *Store {
	return &Store{
		arcStorage: arcStorage,
		registry:   registry,
	}
}

// GetComponent retrieves a component from an entity using generics.
// Returns the component value and a boolean indicating if it was found.
func GetComponent[T any](s *Store, entityID types.EntityID) (T, bool) {
	var zero T

	componentID := GetID[T]()
	if componentID == 0 {
		return zero, false
	}

	if s.registry.isTagByID(componentID) {
		storage := s.arcStorage.GetStorage(entityID)
		if storage == nil {
			return zero, false
		}
		if storage.GetArchetype().Contains(componentID) {
			return zero, true
		}
		return zero, false
	}

	value := s.arcStorage.GetComponent(entityID, componentID)
	if value == nil {
		return zero, false
	}

	component, ok := value.(T)
	return component, ok
}

// SetComponent updates a component for an entity using generics.
// Returns false if the entity or component type doesn't exist.
func SetComponent[T any](s *Store, entityID types.EntityID, component T) bool {
	componentID := GetID[T]()
	if componentID == 0 {
		return false
	}

	if s.registry.isTagByID(componentID) {
		storage := s.arcStorage.GetStorage(entityID)
		if storage == nil {
			return false
		}
		return storage.GetArchetype().Contains(componentID)
	}

	return s.arcStorage.SetComponent(entityID, componentID, component)
}

// AddComponent adds a component to an entity using generics.
// If the entity already has the component, it updates it.
func AddComponent[T any](s *Store, entityID types.EntityID, value T, tick types.Tick) bool {
	componentID := GetID[T]()
	if componentID == 0 {
		return false
	}

	storage := s.arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	arch := storage.GetArchetype()
	if arch.Contains(componentID) {
		return storage.SetComponent(entityID, componentID, value)
	}

	components := make(map[component.ID]interface{}, len(arch.ComponentIDs)+1)
	componentIDs := make([]component.ID, 0, len(arch.ComponentIDs)+1)
	for _, id := range arch.ComponentIDs {
		components[id] = storage.GetComponent(entityID, id)
		componentIDs = append(componentIDs, id)
	}
	components[componentID] = value
	componentIDs = append(componentIDs, componentID)

	if !s.arcStorage.RemoveEntity(entityID, tick) {
		return false
	}
	return s.arcStorage.AddEntity(entityID, tick, componentIDs, components)
}

// HasComponent returns true if an entity has a specific component type.
func HasComponent[T any](s *Store, entityID types.EntityID) bool {
	componentID := GetID[T]()
	if componentID == 0 {
		return false
	}

	if s.registry.isTagByID(componentID) {
		storage := s.arcStorage.GetStorage(entityID)
		if storage == nil {
			return false
		}
		return storage.GetArchetype().Contains(componentID)
	}

	value := s.arcStorage.GetComponent(entityID, componentID)
	return value != nil
}

// RemoveComponent removes a component from an entity using generics.
// Returns false if the entity or component doesn't exist.
func RemoveComponent[T any](s *Store, entityID types.EntityID, tick types.Tick) bool {
	componentID := GetID[T]()
	if componentID == 0 {
		return false
	}

	storage := s.arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	arch := storage.GetArchetype()
	if !arch.Contains(componentID) {
		return false
	}

	components := make(map[component.ID]interface{}, len(arch.ComponentIDs)-1)
	componentIDs := make([]component.ID, 0, len(arch.ComponentIDs)-1)
	for _, id := range arch.ComponentIDs {
		if id == componentID {
			continue
		}
		components[id] = storage.GetComponent(entityID, id)
		componentIDs = append(componentIDs, id)
	}

	if !s.arcStorage.RemoveEntity(entityID, tick) {
		return false
	}
	return s.arcStorage.AddEntity(entityID, tick, componentIDs, components)
}

// EntitiesWithComponentIDs returns all entities that have all the specified component types.
func (s *Store) EntitiesWithComponentIDs(componentIDs []component.ID) []types.EntityID {
	return s.arcStorage.EntitiesWithArchetype(componentIDs)
}

// EntitiesWithFilter returns all entities that match the include/exclude component filters.
func (s *Store) EntitiesWithFilter(includeIDs, excludeIDs []component.ID) []types.EntityID {
	return s.arcStorage.EntitiesWithFilter(includeIDs, excludeIDs)
}

// AddEntity adds a new entity with the given components.
// The component types are automatically registered if not already done.
func (s *Store) AddEntity(entityID types.EntityID, tick types.Tick, components ...interface{}) bool {
	if len(components) == 0 {
		return false
	}

	// Register components and collect their IDs
	componentMap := make(map[component.ID]interface{})
	componentIDs := make([]component.ID, 0, len(components))

	for _, comp := range components {
		t := getReflectType(comp)
		if t == nil {
			return false
		}

		id := s.registry.register(comp)
		componentMap[id] = comp
		componentIDs = append(componentIDs, id)
	}

	return s.arcStorage.AddEntity(entityID, tick, componentIDs, componentMap)
}

// RemoveEntity removes an entity from the store.
func (s *Store) RemoveEntity(entityID types.EntityID, tick types.Tick) bool {
	return s.arcStorage.RemoveEntity(entityID, tick)
}

// EntityExists returns true if an entity exists in the store.
func (s *Store) EntityExists(entityID types.EntityID) bool {
	return s.arcStorage.EntityExists(entityID)
}

// GetArchetypeStorage returns the underlying ArchetypeStorage.
func (s *Store) GetArchetypeStorage() *archetype.ArchetypeStorage {
	return s.arcStorage
}

// GetRegistry returns the underlying ComponentRegistry.
func (s *Store) GetRegistry() *ComponentRegistry {
	return s.registry
}

// Helper to get reflect.Type from a value
func getReflectType(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	// Create a pointer to the value's type for the registry
	return &value
}
