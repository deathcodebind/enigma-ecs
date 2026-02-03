package store

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/types"
)

// EntityBuilder provides a fluent API for building entities with components using generics.
// Example:
//
//	builder := NewEntityBuilder(store)
//	builder.Add(Position{X: 10, Y: 20})
//	builder.Add(Velocity{X: 1, Y: 2})
//	entityID := builder.Build(types.EntityID{Index: 1, Generation: 1}, tick)
type EntityBuilder struct {
	store        *Store
	components   map[component.ID]interface{}
	componentIDs []component.ID
}

// NewEntityBuilder creates a new entity builder.
func NewEntityBuilder(store *Store) *EntityBuilder {
	return &EntityBuilder{
		store:        store,
		components:   make(map[component.ID]interface{}),
		componentIDs: make([]component.ID, 0),
	}
}

// Add adds a component to the entity builder using generics.
// The component type is automatically registered.
func Add[T any](eb *EntityBuilder, component T) *EntityBuilder {
	componentID := Register[T]()
	eb.components[componentID] = component
	eb.componentIDs = append(eb.componentIDs, componentID)
	return eb
}

// AddTag adds a tag component to the entity builder using generics.
// Tag components are marker-only and store no data.
func AddTag[T any](eb *EntityBuilder) *EntityBuilder {
	componentID := RegisterTag[T]()
	eb.components[componentID] = struct{}{}
	eb.componentIDs = append(eb.componentIDs, componentID)
	return eb
}

// Build creates the entity with all the added components.
// Returns false if the entity creation fails.
func (eb *EntityBuilder) Build(entityID types.EntityID, tick types.Tick) bool {
	return eb.store.arcStorage.AddEntity(entityID, tick, eb.componentIDs, eb.components)
}

// ComponentModifier provides a fluent API for modifying entity components.
type ComponentModifier struct {
	store    *Store
	entityID types.EntityID
	failed   bool
}

// NewComponentModifier creates a new component modifier for an entity.
func NewComponentModifier(store *Store, entityID types.EntityID) *ComponentModifier {
	return &ComponentModifier{
		store:    store,
		entityID: entityID,
		failed:   false,
	}
}

// Set updates a component using generics.
// Returns self for chaining.
func Set[T any](cm *ComponentModifier, component T) *ComponentModifier {
	if cm.failed {
		return cm
	}

	if !SetComponent(cm.store, cm.entityID, component) {
		cm.failed = true
	}
	return cm
}

// Get retrieves a component using generics.
// Returns the component and success status.
func Get[T any](cm *ComponentModifier) (T, bool) {
	if cm.failed {
		var zero T
		return zero, false
	}
	return GetComponent[T](cm.store, cm.entityID)
}

// IsFailed returns true if any operation in the chain failed.
func (cm *ComponentModifier) IsFailed() bool {
	return cm.failed
}

// Query provides a fluent API for building component queries.
type Query struct {
	store        *Store
	componentIDs []component.ID
}

// NewQuery creates a new query builder.
func NewQuery(store *Store) *Query {
	return &Query{
		store:        store,
		componentIDs: make([]component.ID, 0),
	}
}

// With adds a component type to the query using generics.
func With[T any](q *Query) *Query {
	componentID := GetID[T]()
	if componentID != 0 {
		q.componentIDs = append(q.componentIDs, componentID)
	}
	return q
}

// Execute runs the query and returns all entities with the specified components.
func (q *Query) Execute() []types.EntityID {
	return q.store.EntitiesWithComponentIDs(q.componentIDs)
}
