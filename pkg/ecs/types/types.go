package types

// Tick represents a version number for tracking changes without locks.
// Similar to Bevy's Tick system.
type Tick uint64

// EntityID is composed of index and generation.
// Index is used for sparse set addressing, Generation avoids stale references.
type EntityID struct {
	Index      uint32
	Generation uint32
}
