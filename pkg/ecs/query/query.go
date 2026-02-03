package query

import (
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/types"
)

// Query executes filtering against the store.
type Query struct {
	store  *store.Store
	filter Filter
}

// NewQuery creates a query from a filter.
func NewQuery(s *store.Store, filter *Filter) *Query {
	if filter == nil {
		filter = NewFilter()
	}
	return &Query{
		store:  s,
		filter: *filter,
	}
}

// Execute returns all entities matching the filter.
func (q *Query) Execute() []types.EntityID {
	return q.store.EntitiesWithFilter(q.filter.WithIDs(), q.filter.WithoutIDs())
}
