package archetype

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/types"
	"sync/atomic"
)

// ArchetypeStorage manages all storages for different archetypes in the ECS system.
// It provides methods to:
// - Find or create a storage for an archetype
// - Add/remove/query entities and their components
// - Iterate over all entities with specific component combinations
//
// Uses Tick-based versioning instead of locks for lock-free reads.
type ArchetypeStorage struct {
	registry        *Registry
	storages        atomic.Pointer[map[uint64]*Storage]
	entityToStorage atomic.Pointer[map[types.EntityID]uint64]
	currentTick     atomic.Uint64
}

// NewArchetypeStorage creates a new ArchetypeStorage with the given component registry.
func NewArchetypeStorage(componentReg *component.TypeRegistry) *ArchetypeStorage {
	storages := make(map[uint64]*Storage)
	entities := make(map[types.EntityID]uint64)

	as := &ArchetypeStorage{
		registry: NewRegistry(componentReg),
	}
	as.storages.Store(&storages)
	as.entityToStorage.Store(&entities)
	return as
}

// GetOrCreateStorage returns an existing storage for an archetype or creates a new one.
// This method uses compare-and-swap semantics to avoid locks.
func (as *ArchetypeStorage) GetOrCreateStorage(componentIDs []component.ID) *Storage {
	arch := as.registry.GetOrCreate(componentIDs)
	hash := arch.Hash()

	// First attempt: read-only check (no lock needed)
	storages := *as.storages.Load()
	if storage, ok := storages[hash]; ok {
		return storage
	}

	// Need to create new storage - use CAS to ensure only one creation
	newStorage := NewStorage(arch, as.registry.ComponentRegistry())

	// Keep retrying until we successfully update or find an existing one
	for {
		currentStorages := as.storages.Load()
		if storage, ok := (*currentStorages)[hash]; ok {
			return storage
		}

		// Create new map with the new storage
		newStorages := make(map[uint64]*Storage)
		for k, v := range *currentStorages {
			newStorages[k] = v
		}
		newStorages[hash] = newStorage

		// Attempt to swap
		if as.storages.CompareAndSwap(currentStorages, &newStorages) {
			return newStorage
		}
		// If CAS failed, loop and try again (concurrent creation)
	}
}

// EntitiesWithFilter returns all entities that include all withIDs and exclude any withoutIDs.
func (as *ArchetypeStorage) EntitiesWithFilter(withIDs, withoutIDs []component.ID) []types.EntityID {
	storages := as.storages.Load()
	result := make([]types.EntityID, 0)

	for _, storage := range *storages {
		arch := storage.GetArchetype()
		if !archetypeContainsAll(arch, withIDs) {
			continue
		}
		if archetypeContainsAny(arch, withoutIDs) {
			continue
		}
		result = append(result, storage.Entities()...)
	}

	return result
}

func archetypeContainsAll(arch *Archetype, ids []component.ID) bool {
	for _, id := range ids {
		if !arch.Contains(id) {
			return false
		}
	}
	return true
}

func archetypeContainsAny(arch *Archetype, ids []component.ID) bool {
	for _, id := range ids {
		if arch.Contains(id) {
			return true
		}
	}
	return false
}

// AddEntity adds an entity to the appropriate storage based on its components.
// components should map component.ID to component instance.
// Uses atomic operations for lock-free updates.
func (as *ArchetypeStorage) AddEntity(entityID types.EntityID, tick types.Tick, componentIDs []component.ID, components map[component.ID]interface{}) bool {
	storage := as.GetOrCreateStorage(componentIDs)
	if !storage.Add(entityID, tick, components) {
		return false
	}

	// Update entity-to-storage mapping with CAS
	for {
		currentMap := as.entityToStorage.Load()

		// Check if entity already exists (shouldn't happen if Add succeeded, but be safe)
		if _, ok := (*currentMap)[entityID]; ok {
			return false
		}

		// Create new map with the entity
		newMap := make(map[types.EntityID]uint64)
		for k, v := range *currentMap {
			newMap[k] = v
		}
		newMap[entityID] = storage.GetArchetype().Hash()

		// Attempt to swap
		if as.entityToStorage.CompareAndSwap(currentMap, &newMap) {
			break
		}
		// If CAS failed, retry
	}

	// Update current tick
	as.currentTick.Store(uint64(tick))
	return true
}

// RemoveEntity removes an entity from its storage.
// Returns false if the entity doesn't exist.
func (as *ArchetypeStorage) RemoveEntity(entityID types.EntityID, tick types.Tick) bool {
	// Find which storage contains this entity
	entityMap := as.entityToStorage.Load()
	hash, ok := (*entityMap)[entityID]
	if !ok {
		return false
	}

	storages := as.storages.Load()
	storage, ok := (*storages)[hash]
	if !ok {
		return false
	}

	if !storage.Remove(entityID, tick) {
		return false
	}

	// Update entity-to-storage mapping with CAS
	for {
		currentMap := as.entityToStorage.Load()

		// Create new map without the entity
		newMap := make(map[types.EntityID]uint64)
		for k, v := range *currentMap {
			if k != entityID {
				newMap[k] = v
			}
		}

		// Attempt to swap
		if as.entityToStorage.CompareAndSwap(currentMap, &newMap) {
			break
		}
		// If CAS failed, retry
	}

	as.currentTick.Store(uint64(tick))
	return true
}

// GetStorage returns the storage containing the given entity (lock-free read).
// Returns nil if the entity doesn't exist.
func (as *ArchetypeStorage) GetStorage(entityID types.EntityID) *Storage {
	entityMap := as.entityToStorage.Load()
	hash, ok := (*entityMap)[entityID]
	if !ok {
		return nil
	}

	storages := as.storages.Load()
	return (*storages)[hash]
}

// GetComponent retrieves a component for an entity (lock-free read).
func (as *ArchetypeStorage) GetComponent(entityID types.EntityID, componentID component.ID) interface{} {
	storage := as.GetStorage(entityID)
	if storage == nil {
		return nil
	}
	return storage.GetComponent(entityID, componentID)
}

// SetComponent updates a component for an entity.
func (as *ArchetypeStorage) SetComponent(entityID types.EntityID, componentID component.ID, component interface{}) bool {
	storage := as.GetStorage(entityID)
	if storage == nil {
		return false
	}
	return storage.SetComponent(entityID, componentID, component)
}

// EntityExists returns true if the entity exists in any storage (lock-free read).
func (as *ArchetypeStorage) EntityExists(entityID types.EntityID) bool {
	entityMap := as.entityToStorage.Load()
	_, ok := (*entityMap)[entityID]
	return ok
}

// EntitiesWithArchetype returns all entities in a specific archetype (lock-free read).
func (as *ArchetypeStorage) EntitiesWithArchetype(componentIDs []component.ID) []types.EntityID {
	arch := as.registry.GetOrCreate(componentIDs)
	storages := as.storages.Load()
	storage, ok := (*storages)[arch.Hash()]
	if !ok {
		return []types.EntityID{}
	}

	return storage.Entities()
}

// EntitiesWithArchetypeRef returns all entities in a storage for the given archetype reference (lock-free read).
func (as *ArchetypeStorage) EntitiesWithArchetypeRef(arch *Archetype) []types.EntityID {
	storages := as.storages.Load()
	storage, ok := (*storages)[arch.Hash()]
	if !ok {
		return []types.EntityID{}
	}

	return storage.Entities()
}

// AllStorages returns all storages as a snapshot (lock-free read).
func (as *ArchetypeStorage) AllStorages() []*Storage {
	storages := as.storages.Load()
	result := make([]*Storage, 0, len(*storages))
	for _, storage := range *storages {
		result = append(result, storage)
	}
	return result
}

// StorageCount returns the number of different archetypes/storages (lock-free read).
func (as *ArchetypeStorage) StorageCount() int {
	storages := as.storages.Load()
	return len(*storages)
}

// EntityCount returns the total number of entities across all storages (lock-free read).
func (as *ArchetypeStorage) EntityCount() int {
	return len(*as.entityToStorage.Load())
}

// GetCurrentTick returns the current tick of the system (lock-free read).
func (as *ArchetypeStorage) GetCurrentTick() types.Tick {
	return types.Tick(as.currentTick.Load())
}

// Registry returns the underlying archetype registry.
func (as *ArchetypeStorage) Registry() *Registry {
	return as.registry
}
