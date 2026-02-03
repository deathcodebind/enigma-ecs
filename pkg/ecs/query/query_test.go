package query

import (
	"enigma-ecs/pkg/ecs/archetype"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/types"
	"testing"
)

type Position struct {
	X, Y float64
}

type Velocity struct {
	DX, DY float64
}

type Player struct{}

func TestFilter(t *testing.T) {
	// Create registry and register types
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := store.NewComponentRegistry(componentReg)
	store.NewStore(arcStorage, registry)

	// Register component types
	store.Register[Position]()
	store.Register[Velocity]()
	store.Register[Player]()

	posID := store.GetID[Position]()
	velID := store.GetID[Velocity]()
	playerID := store.GetID[Player]()

	// Create filter with WithComponent and WithoutComponent
	filter := NewFilterGeneric().
		WithComponent(posID).
		WithComponent(velID).
		WithoutComponent(playerID)

	if len(filter.ToFilter().WithIDs()) != 2 {
		t.Fatalf("expected 2 withIDs, got %d", len(filter.ToFilter().WithIDs()))
	}
	if len(filter.ToFilter().WithoutIDs()) != 1 {
		t.Fatalf("expected 1 withoutIDs, got %d", len(filter.ToFilter().WithoutIDs()))
	}
}

func TestBuilder(t *testing.T) {
	// Setup
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := store.NewComponentRegistry(componentReg)
	s := store.NewStore(arcStorage, registry)

	store.Register[Position]()
	store.Register[Velocity]()

	posID := store.GetID[Position]()
	velID := store.GetID[Velocity]()

	// Use builder to create query
	query := NewBuilderGeneric(s).
		WithComponent(posID).
		WithComponent(velID).
		Build()

	if query == nil {
		t.Fatal("expected query to be non-nil")
	}
	if len(query.filter.WithIDs()) != 2 {
		t.Fatalf("expected 2 withIDs, got %d", len(query.filter.WithIDs()))
	}
}

func TestQueryExecute(t *testing.T) {
	// Setup
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := store.NewComponentRegistry(componentReg)
	s := store.NewStore(arcStorage, registry)

	store.Register[Position]()
	store.Register[Velocity]()

	posID := store.GetID[Position]()
	velID := store.GetID[Velocity]()

	// Add entities
	e1 := types.EntityID{Index: 1, Generation: 1}
	builder1 := store.NewEntityBuilder(s)
	store.Add(builder1, Position{X: 1, Y: 2})
	if !builder1.Build(e1, types.Tick(1)) {
		t.Fatal("expected entity 1 build to succeed")
	}

	e2 := types.EntityID{Index: 2, Generation: 1}
	builder2 := store.NewEntityBuilder(s)
	store.Add(builder2, Position{X: 3, Y: 4})
	store.Add(builder2, Velocity{DX: 1, DY: 1})
	if !builder2.Build(e2, types.Tick(1)) {
		t.Fatal("expected entity 2 build to succeed")
	}

	// Query for entities with Position only
	query1 := NewBuilderGeneric(s).WithComponent(posID).Build()
	results1 := query1.Execute()
	if len(results1) != 2 {
		t.Fatalf("expected 2 entities with Position, got %d", len(results1))
	}

	// Query for entities with both Position and Velocity
	query2 := NewBuilderGeneric(s).
		WithComponent(posID).
		WithComponent(velID).
		Build()
	results2 := query2.Execute()
	if len(results2) != 1 {
		t.Fatalf("expected 1 entity with Position and Velocity, got %d", len(results2))
	}
	if results2[0] != e2 {
		t.Fatalf("expected entity %v, got %v", e2, results2[0])
	}
}

func TestQueryWithout(t *testing.T) {
	// Setup
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := store.NewComponentRegistry(componentReg)
	s := store.NewStore(arcStorage, registry)

	store.Register[Position]()
	store.Register[Player]()

	posID := store.GetID[Position]()
	playerID := store.GetID[Player]()

	// Add entities
	e1 := types.EntityID{Index: 1, Generation: 1}
	builder1 := store.NewEntityBuilder(s)
	store.Add(builder1, Position{X: 1, Y: 2})
	if !builder1.Build(e1, types.Tick(1)) {
		t.Fatal("expected entity 1 build to succeed")
	}

	e2 := types.EntityID{Index: 2, Generation: 1}
	builder2 := store.NewEntityBuilder(s)
	store.Add(builder2, Position{X: 3, Y: 4})
	store.Add(builder2, Player{})
	if !builder2.Build(e2, types.Tick(1)) {
		t.Fatal("expected entity 2 build to succeed")
	}

	// Query for entities with Position but without Player
	query := NewBuilderGeneric(s).
		WithComponent(posID).
		WithoutComponent(playerID).
		Build()
	results := query.Execute()
	if len(results) != 1 {
		t.Fatalf("expected 1 entity with Position and without Player, got %d", len(results))
	}
	if results[0] != e1 {
		t.Fatalf("expected entity %v, got %v", e1, results[0])
	}
}
