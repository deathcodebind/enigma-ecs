package query

import (
	"enigma-ecs/pkg/ecs/component"
)

// Filter defines include/exclude component conditions for queries.
type Filter struct {
	withIDs    []component.ID
	withoutIDs []component.ID
}

// NewFilter creates an empty filter.
func NewFilter() *Filter {
	return &Filter{
		withIDs:    make([]component.ID, 0),
		withoutIDs: make([]component.ID, 0),
	}
}

// With adds a required component ID to the filter.
func (f *Filter) With(id component.ID) *Filter {
	if id != 0 {
		f.withIDs = append(f.withIDs, id)
	}
	return f
}

// Without adds an excluded component ID to the filter.
func (f *Filter) Without(id component.ID) *Filter {
	if id != 0 {
		f.withoutIDs = append(f.withoutIDs, id)
	}
	return f
}

// WithIDs returns the include component IDs.
func (f *Filter) WithIDs() []component.ID {
	return f.withIDs
}

// WithoutIDs returns the exclude component IDs.
func (f *Filter) WithoutIDs() []component.ID {
	return f.withoutIDs
}
