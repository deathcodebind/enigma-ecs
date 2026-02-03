package query

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"
)

// Builder provides a fluent API for building queries.
type Builder struct {
	store  *store.Store
	filter *Filter
}

// NewBuilder creates a new query builder.
func NewBuilder(s *store.Store) *Builder {
	return &Builder{
		store:  s,
		filter: NewFilter(),
	}
}

// With adds a required component ID to the query.
func (b *Builder) With(id component.ID) *Builder {
	b.filter.With(id)
	return b
}

// Without adds an excluded component ID to the query.
func (b *Builder) Without(id component.ID) *Builder {
	b.filter.Without(id)
	return b
}

// Build finalizes the query.
func (b *Builder) Build() *Query {
	return &Query{
		store:  b.store,
		filter: *b.filter,
	}
}
