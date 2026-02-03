package query

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"
)

// BuilderGeneric provides generic type support for query building.
type BuilderGeneric struct {
	builder *Builder
}

// NewBuilderGeneric creates a query builder with fluent generic API.
func NewBuilderGeneric(s *store.Store) *BuilderGeneric {
	return &BuilderGeneric{
		builder: NewBuilder(s),
	}
}

// WithComponent adds a required component type using a helper function.
func (bg *BuilderGeneric) WithComponent(id component.ID) *BuilderGeneric {
	bg.builder.With(id)
	return bg
}

// WithoutComponent adds an excluded component type using a helper function.
func (bg *BuilderGeneric) WithoutComponent(id component.ID) *BuilderGeneric {
	bg.builder.Without(id)
	return bg
}

// Build finalizes the query.
func (bg *BuilderGeneric) Build() *Query {
	return bg.builder.Build()
}

// FilterGeneric provides generic support for filters.
type FilterGeneric struct {
	filter *Filter
}

// NewFilterGeneric creates a new generic filter.
func NewFilterGeneric() *FilterGeneric {
	return &FilterGeneric{
		filter: NewFilter(),
	}
}

// WithComponent adds a required component type.
func (fg *FilterGeneric) WithComponent(id component.ID) *FilterGeneric {
	fg.filter.With(id)
	return fg
}

// WithoutComponent adds an excluded component type.
func (fg *FilterGeneric) WithoutComponent(id component.ID) *FilterGeneric {
	fg.filter.Without(id)
	return fg
}

// ToFilter returns the underlying filter.
func (fg *FilterGeneric) ToFilter() *Filter {
	return fg.filter
}
