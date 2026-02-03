package archetype

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/types"
	"reflect"
	"sync/atomic"
)

// ComponentColumn stores all instances of a single component type for an archetype.
// Components are stored in a dense array, indexed by entity position in the archetype.
type ComponentColumn struct {
	// componentType is the reflect.Type of components in this column
	componentType reflect.Type
	// values is a slice of component values (reflected as interface{})
	values []interface{}
	// length is the current number of components stored
	length atomic.Int32
}

// NewComponentColumn creates a new component column for a specific type.
func NewComponentColumn(componentType reflect.Type) *ComponentColumn {
	return &ComponentColumn{
		componentType: componentType,
		values:        make([]interface{}, 16),
	}
}

// Append adds a new component instance to the column and returns its position.
// This is called when a new entity is added to the archetype.
func (cc *ComponentColumn) Append(component interface{}) int {
	pos := int(cc.length.Load())
	if pos >= len(cc.values) {
		// Grow capacity
		newCap := cap(cc.values) * 2
		if newCap == 0 {
			newCap = 16
		}
		newValues := make([]interface{}, newCap)
		copy(newValues, cc.values)
		cc.values = newValues
	}
	cc.values[pos] = component
	cc.length.Store(int32(pos + 1))
	return pos
}

// Get retrieves a component at the specified position.
func (cc *ComponentColumn) Get(pos int) interface{} {
	if pos < 0 || pos >= int(cc.length.Load()) {
		return nil
	}
	return cc.values[pos]
}

// Set updates a component at the specified position.
func (cc *ComponentColumn) Set(pos int, component interface{}) bool {
	if pos < 0 || pos >= int(cc.length.Load()) {
		return false
	}
	cc.values[pos] = component
	return true
}

// RemoveSwap removes the component at pos by swapping it with the last element.
// Returns the swapped component (if any) so it can be updated in another column.
func (cc *ComponentColumn) RemoveSwap(pos int) interface{} {
	currentLen := int(cc.length.Load())
	if pos < 0 || pos >= currentLen {
		return nil
	}

	lastPos := currentLen - 1
	if pos != lastPos {
		// Swap with last
		lastComponent := cc.values[lastPos]
		cc.values[pos] = lastComponent
	}

	cc.length.Store(int32(lastPos))
	return cc.values[lastPos]
}

// Len returns the current number of components in the column.
func (cc *ComponentColumn) Len() int {
	return int(cc.length.Load())
}

// Storage manages all component data for a specific Archetype.
// It maintains:
// - A SparseSet mapping EntityIDs to their position within this archetype
// - A set of ComponentColumns, one for each component type in the archetype
type Storage struct {
	archetype *Archetype
	// entitySet maps EntityID to the entity's position within this archetype's dense storage
	entitySet *types.SparseSet
	// columns maps component.ID to its ComponentColumn storage
	columns map[component.ID]*ComponentColumn
	// tagIDs marks components that are tags (marker-only)
	tagIDs map[component.ID]struct{}
	// componentIDToIndex maps component.ID to its index in the archetype's ComponentIDs
	componentIDToIndex map[component.ID]int
	// currentTick tracks the version of this storage
	currentTick types.Tick
}

// NewStorage creates a new Storage for an Archetype.
func NewStorage(arch *Archetype, typeReg *component.TypeRegistry) *Storage {
	s := &Storage{
		archetype:          arch,
		entitySet:          types.NewSparseSet(),
		columns:            make(map[component.ID]*ComponentColumn),
		tagIDs:             make(map[component.ID]struct{}),
		componentIDToIndex: make(map[component.ID]int),
	}

	// Initialize columns for each component type
	for i, componentID := range arch.ComponentIDs {
		s.componentIDToIndex[componentID] = i
		if typeReg != nil && typeReg.IsTag(componentID) {
			s.tagIDs[componentID] = struct{}{}
			continue
		}
		s.columns[componentID] = NewComponentColumn(nil)
	}

	return s
}

// Add inserts a new entity and its components into this storage.
// components should be a map of component.ID -> component instance
// Returns false if the entity already exists in this storage.
func (s *Storage) Add(entityID types.EntityID, tick types.Tick, components map[component.ID]interface{}) bool {
	if !s.entitySet.Add(entityID, tick) {
		return false
	}

	s.currentTick = tick

	// Add each component to its column
	for componentID, component := range components {
		if col, ok := s.columns[componentID]; ok {
			col.Append(component)
		}
	}

	return true
}

// Remove removes an entity and its components from this storage.
// Returns false if the entity doesn't exist in this storage.
func (s *Storage) Remove(entityID types.EntityID, tick types.Tick) bool {
	pos, ok := s.entitySet.GetDenseIndex(entityID)
	if !ok {
		return false
	}

	s.currentTick = tick

	// Remove from all columns using swap-remove pattern
	for _, col := range s.columns {
		col.RemoveSwap(pos)
	}

	// Remove from entity set
	return s.entitySet.Remove(entityID, tick)
}

// GetComponent retrieves a component for an entity.
func (s *Storage) GetComponent(entityID types.EntityID, componentID component.ID) interface{} {
	pos, ok := s.entitySet.GetDenseIndex(entityID)
	if !ok {
		return nil
	}

	col, ok := s.columns[componentID]
	if !ok {
		if _, isTag := s.tagIDs[componentID]; isTag {
			return struct{}{}
		}
		return nil
	}

	return col.Get(pos)
}

// SetComponent updates a component for an entity.
func (s *Storage) SetComponent(entityID types.EntityID, componentID component.ID, component interface{}) bool {
	pos, ok := s.entitySet.GetDenseIndex(entityID)
	if !ok {
		return false
	}

	col, ok := s.columns[componentID]
	if !ok {
		if _, isTag := s.tagIDs[componentID]; isTag {
			return true
		}
		return false
	}

	return col.Set(pos, component)
}

// Contains returns true if the entity exists in this storage.
func (s *Storage) Contains(entityID types.EntityID) bool {
	return s.entitySet.Contains(entityID)
}

// Entities returns a copy of all entities in this storage.
func (s *Storage) Entities() []types.EntityID {
	return s.entitySet.Dense()
}

// Len returns the number of entities in this storage.
func (s *Storage) Len() int {
	return s.entitySet.Len()
}

// GetArchetype returns the Archetype this storage manages.
func (s *Storage) GetArchetype() *Archetype {
	return s.archetype
}

// GetCurrentTick returns the current tick of this storage.
func (s *Storage) GetCurrentTick() types.Tick {
	return s.currentTick
}

// GetColumn returns the ComponentColumn for a given component ID.
func (s *Storage) GetColumn(componentID component.ID) *ComponentColumn {
	return s.columns[componentID]
}
