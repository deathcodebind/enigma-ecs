package system

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/types"
	"enigma-ecs/pkg/ecs/world"
)

// System is the interface that all ECS systems must implement.
// Systems are executed during a Stage of the Dispatcher.
type System interface {
	// Run executes the system logic with the given context.
	// Systems can read via Query and write via Commands.
	Run(ctx *Context)
}

// Context provides access to commands and query helpers for a system.
type Context struct {
	Commands *command.Commands
	Query    *QueryContext
	Events   *event.EventWriter
	Event    any
}

// QueryContext provides query and modifier helpers for reading and writing components.
type QueryContext struct {
	store *store.Store
}

// NewQueryContext creates a new QueryContext from a component store.
func NewQueryContext(s *store.Store) *QueryContext {
	return &QueryContext{store: s}
}

// Store returns the underlying component store.
func (q *QueryContext) Store() *store.Store {
	return q.store
}

// NewQuery creates a new query builder.
func (q *QueryContext) NewQuery() *store.Query {
	if q == nil || q.store == nil {
		return nil
	}
	return store.NewQuery(q.store)
}

// Modifier creates a component modifier for an entity.
func (q *QueryContext) Modifier(entityID types.EntityID) *store.ComponentModifier {
	if q == nil || q.store == nil {
		return nil
	}
	return store.NewComponentModifier(q.store, entityID)
}

// SystemFunc is a function-based system for convenience (commands-only).
type SystemFunc func(commands *command.Commands)

// Run implements the System interface for SystemFunc.
func (sf SystemFunc) Run(ctx *Context) {
	if sf == nil {
		return
	}
	if ctx == nil {
		sf(nil)
		return
	}
	sf(ctx.Commands)
}

// SystemFuncNoArgs is a system function with no parameters.
type SystemFuncNoArgs func()

// Run implements the System interface for SystemFuncNoArgs.
func (sf SystemFuncNoArgs) Run(_ *Context) {
	if sf == nil {
		return
	}
	sf()
}

// SystemFuncQuery is a system function that only needs query access.
type SystemFuncQuery func(query *QueryContext)

// Run implements the System interface for SystemFuncQuery.
func (sf SystemFuncQuery) Run(ctx *Context) {
	if sf == nil {
		return
	}
	if ctx == nil {
		sf(nil)
		return
	}
	sf(ctx.Query)
}

// SystemFuncCommandsQuery is a system function with commands and query access.
type SystemFuncCommandsQuery func(commands *command.Commands, query *QueryContext)

// Run implements the System interface for SystemFuncCommandsQuery.
func (sf SystemFuncCommandsQuery) Run(ctx *Context) {
	if sf == nil {
		return
	}
	if ctx == nil {
		sf(nil, nil)
		return
	}
	sf(ctx.Commands, ctx.Query)
}

// SystemWithQuery combines querying and system execution.
// Useful for systems that need to iterate over entities with specific components.
type SystemWithQuery interface {
	// GetComponentTypes returns the component types this system queries for.
	GetComponentTypes() []interface{}

	// ProcessEntity is called for each entity matching the query.
	ProcessEntity(entityID world.EntityID, components map[string]interface{}, commands *command.Commands)
}
