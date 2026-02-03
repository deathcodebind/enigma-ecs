//go:build ignore
// +build ignore

package world

import (
	"sync/atomic"
)

// SparseSet provides O(1) insert/remove/contains for EntityID.
// It uses a sparse array to index into a dense array with Tick-based versioning.
// Optimized with pre-allocation to reduce GC pressure.
type SparseSet struct {
	sparse      []uint32 // stores dense index + 1, 0 means empty
	generations []uint32
	dense       []EntityID
	changeTick  atomic.Uint64 // tracks the tick of the last change
	capacity    int            // initial capacity hint
}

// NewSparseSet creates an empty sparse set with default capacity.
func NewSparseSet() *SparseSet {
	return NewSparseSetWithCapacity(64) // 默认容量64
}

// NewSparseSetWithCapacity creates a sparse set with pre-allocated capacity.
func NewSparseSetWithCapacity(capacity int) *SparseSet {
	if capacity < 16 {
		capacity = 16
	}
	return &SparseSet{
		sparse:      make([]uint32, 0, capacity),
		generations: make([]uint32, 0, capacity),
		dense:       make([]EntityID, 0, capacity),
		capacity:    capacity,
	}
}

// Len returns the number of entities in the set (lock-free read).
func (s *SparseSet) Len() int {
	return len(s.dense)
}

// Contains returns true if the entity is in the set (lock-free read).
func (s *SparseSet) Contains(id EntityID) bool {
	idx := int(id.Index)
	if idx >= len(s.sparse) {
		return false
	}
	sparseVal := s.sparse[idx]
	if sparseVal == 0 {
		return false
	}
	if idx >= len(s.generations) || s.generations[idx] != id.Generation {
		return false
	}
	denseIndex := int(sparseVal - 1)
	if denseIndex < 0 || denseIndex >= len(s.dense) {
		return false
	}
	return s.dense[denseIndex] == id
}

// GetDenseIndex returns the dense index of the entity if present (lock-free read).
func (s *SparseSet) GetDenseIndex(id EntityID) (int, bool) {
	idx := int(id.Index)
	if idx >= len(s.sparse) {
		return 0, false
	}
	sparseVal := s.sparse[idx]
	if sparseVal == 0 {
		return 0, false
	}
	if idx >= len(s.generations) || s.generations[idx] != id.Generation {
		return 0, false
	}
	denseIndex := int(sparseVal - 1)
	if denseIndex < 0 || denseIndex >= len(s.dense) {
		return 0, false
	}
	if s.dense[denseIndex] != id {
		return 0, false
	}
	return denseIndex, true
}

// Add inserts the entity into the set. Returns false if already present.
// Updates the changeTick to mark this set as modified.
func (s *SparseSet) Add(id EntityID, tick Tick) bool {
	idx := int(id.Index)
	if idx >= len(s.sparse) {
		s.ensureCapacity(idx)
	}
	if s.sparse[idx] != 0 && idx < len(s.generations) && s.generations[idx] == id.Generation {
		denseIndex := int(s.sparse[idx] - 1)
		if denseIndex >= 0 && denseIndex < len(s.dense) && s.dense[denseIndex] == id {
			return false
		}
	}

	s.dense = append(s.dense, id)
	s.sparse[idx] = uint32(len(s.dense))
	if idx >= len(s.generations) {
		s.generations = append(s.generations, make([]uint32, idx-len(s.generations)+1)...)
	}
	s.generations[idx] = id.Generation
	s.changeTick.Store(uint64(tick))
	return true
}

// Remove deletes the entity from the set. Returns false if not present.
// Updates the changeTick to mark this set as modified.
func (s *SparseSet) Remove(id EntityID, tick Tick) bool {
	idx := int(id.Index)
	if idx >= len(s.sparse) {
		return false
	}
	sparseVal := s.sparse[idx]
	if sparseVal == 0 {
		return false
	}
	if idx >= len(s.generations) || s.generations[idx] != id.Generation {
		return false
	}

	denseIndex := int(sparseVal - 1)
	if denseIndex < 0 || denseIndex >= len(s.dense) {
		return false
	}
	if s.dense[denseIndex] != id {
		return false
	}

	lastIndex := len(s.dense) - 1
	lastEntity := s.dense[lastIndex]
	s.dense[denseIndex] = lastEntity
	s.dense = s.dense[:lastIndex]

	s.sparse[idx] = 0
	if denseIndex != lastIndex {
		lastEntityIndex := int(lastEntity.Index)
		if lastEntityIndex < len(s.sparse) {
			s.sparse[lastEntityIndex] = uint32(denseIndex + 1)
		}
	}
	s.changeTick.Store(uint64(tick))
	return true
}

// Dense returns a copy of the dense entity slice (lock-free read).
func (s *SparseSet) Dense() []EntityID {
	out := make([]EntityID, len(s.dense))
	copy(out, s.dense)
	return out
}

// GetChangeTick returns the tick when this set was last modified.
func (s *SparseSet) GetChangeTick() Tick {
	return Tick(s.changeTick.Load())
}

func (s *SparseSet) ensureCapacity(index int) {
	if index < len(s.sparse) {
		return
	}
	extend := make([]uint32, index-len(s.sparse)+1)
	s.sparse = append(s.sparse, extend...)
}
