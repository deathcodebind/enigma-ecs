package world

import "enigma-ecs/pkg/ecs/types"

// SparseSet is an alias to types.SparseSet for backward compatibility.
type SparseSet = types.SparseSet

// NewSparseSet creates an empty sparse set.
func NewSparseSet() *SparseSet {
	return types.NewSparseSet()
}
