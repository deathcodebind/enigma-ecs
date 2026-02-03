package archetype

import (
	"enigma-ecs/pkg/ecs/component"
	"fmt"
	"reflect"
	"sort"
)

// Archetype represents a unique combination of component types.
// All entities with the same set of components belong to the same Archetype.
type Archetype struct {
	// ComponentIDs is a sorted list of component IDs in this archetype.
	ComponentIDs []component.ID
	// hash is a unique identifier for this archetype composition.
	hash uint64
}

// NewArchetype creates a new Archetype from a set of component IDs.
// The input IDs should be unique; duplicates will be automatically removed.
func NewArchetype(componentIDs []component.ID) *Archetype {
	if len(componentIDs) == 0 {
		return &Archetype{
			ComponentIDs: []component.ID{},
			hash:         0,
		}
	}

	// Deduplicate and sort for canonical representation
	seen := make(map[component.ID]bool)
	unique := []component.ID{}
	for _, id := range componentIDs {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	sort.Slice(unique, func(i, j int) bool {
		return unique[i] < unique[j]
	})

	// Compute hash
	hash := computeHash(unique)

	return &Archetype{
		ComponentIDs: unique,
		hash:         hash,
	}
}

// Hash returns a unique identifier for this archetype composition.
func (a *Archetype) Hash() uint64 {
	return a.hash
}

// Contains returns true if this archetype contains the given component ID.
func (a *Archetype) Contains(id component.ID) bool {
	for _, cid := range a.ComponentIDs {
		if cid == id {
			return true
		}
	}
	return false
}

// IsSuperset returns true if this archetype contains all components of other.
func (a *Archetype) IsSuperset(other *Archetype) bool {
	if len(a.ComponentIDs) < len(other.ComponentIDs) {
		return false
	}

	j := 0
	for i := 0; i < len(other.ComponentIDs); i++ {
		found := false
		for j < len(a.ComponentIDs) {
			if a.ComponentIDs[j] == other.ComponentIDs[i] {
				found = true
				j++
				break
			}
			if a.ComponentIDs[j] > other.ComponentIDs[i] {
				break
			}
			j++
		}
		if !found {
			return false
		}
	}
	return true
}

// String returns a string representation of this archetype.
func (a *Archetype) String() string {
	if len(a.ComponentIDs) == 0 {
		return "Archetype{empty}"
	}
	return fmt.Sprintf("Archetype{ids:%v, hash:%d}", a.ComponentIDs, a.hash)
}

// computeHash generates a unique hash for a sorted list of component IDs.
func computeHash(ids []component.ID) uint64 {
	const fnvPrime uint64 = 16777619
	const fnvOffset uint64 = 2166136261

	hash := fnvOffset
	for _, id := range ids {
		hash ^= uint64(id)
		hash *= fnvPrime
	}
	return hash
}

// Registry manages a collection of archetypes and their relationships.
type Registry struct {
	archetypes   map[uint64]*Archetype
	componentReg *component.TypeRegistry
}

// NewRegistry creates a new archetype registry.
func NewRegistry(componentReg *component.TypeRegistry) *Registry {
	return &Registry{
		archetypes:   make(map[uint64]*Archetype),
		componentReg: componentReg,
	}
}

// GetOrCreate returns an existing archetype or creates a new one.
func (r *Registry) GetOrCreate(componentIDs []component.ID) *Archetype {
	arch := NewArchetype(componentIDs)
	hash := arch.Hash()

	if existing, ok := r.archetypes[hash]; ok {
		return existing
	}

	r.archetypes[hash] = arch
	return arch
}

// Get returns an archetype by its hash, or nil if not found.
func (r *Registry) Get(hash uint64) *Archetype {
	return r.archetypes[hash]
}

// FromTypes creates an archetype from reflect.Type values, automatically registering them.
func (r *Registry) FromTypes(types []reflect.Type) *Archetype {
	ids := make([]component.ID, len(types))
	for i, t := range types {
		ids[i] = r.componentReg.Register(t)
	}
	return r.GetOrCreate(ids)
}

// ComponentRegistry returns the underlying component type registry.
func (r *Registry) ComponentRegistry() *component.TypeRegistry {
	return r.componentReg
}
