package store

import (
	"enigma-ecs/pkg/ecs/archetype"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/types"
	"testing"
)

// Test components
type Position struct {
	X, Y float32
}

type Velocity struct {
	DX, DY float32
}

type Health struct {
	HP    int
	MaxHP int
}

// TestComponentRegistry tests the generic component registration
func TestComponentRegistry(t *testing.T) {
	registry := NewComponentRegistry(component.NewTypeRegistry())

	// Register Position
	posID := registry.register((*Position)(nil))
	if posID == 0 {
		t.Fatal("expected non-zero component ID for Position")
	}

	// Register Velocity
	velID := registry.register((*Velocity)(nil))
	if velID == 0 {
		t.Fatal("expected non-zero component ID for Velocity")
	}

	// IDs should be different
	if posID == velID {
		t.Fatal("expected different IDs for different component types")
	}

	// Registering again should return same ID
	posID2 := registry.register((*Position)(nil))
	if posID != posID2 {
		t.Fatal("expected same ID for same component type")
	}

	// GetID should work
	retrieved := registry.getID((*Position)(nil))
	if retrieved != posID {
		t.Fatalf("expected retrieved ID %d, got %d", posID, retrieved)
	}
}

// TestStoreGetSetComponent tests generic get/set operations
func TestStoreGetSetComponent(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := NewComponentRegistry(componentReg)
	store := NewStore(arcStorage, registry)

	// Register components
	Register[Position]()
	Register[Velocity]()

	entityID := types.EntityID{Index: 1, Generation: 1}

	// Add entity with components using builder
	builder := NewEntityBuilder(store)
	Add(builder, Position{X: 10, Y: 20})
	Add(builder, Velocity{DX: 1, DY: 2})

	if !builder.Build(entityID, types.Tick(1)) {
		t.Fatal("expected entity creation to succeed")
	}

	// Get Position
	pos, ok := GetComponent[Position](store, entityID)
	if !ok {
		t.Fatal("expected to retrieve Position component")
	}
	if pos.X != 10 || pos.Y != 20 {
		t.Fatalf("expected Position(10, 20), got Position(%f, %f)", pos.X, pos.Y)
	}

	// Get Velocity
	vel, ok := GetComponent[Velocity](store, entityID)
	if !ok {
		t.Fatal("expected to retrieve Velocity component")
	}
	if vel.DX != 1 || vel.DY != 2 {
		t.Fatalf("expected Velocity(1, 2), got Velocity(%f, %f)", vel.DX, vel.DY)
	}

	// Update Position
	newPos := Position{X: 30, Y: 40}
	if !SetComponent(store, entityID, newPos) {
		t.Fatal("expected SetComponent to succeed")
	}

	// Verify update
	pos, ok = GetComponent[Position](store, entityID)
	if !ok || pos.X != 30 || pos.Y != 40 {
		t.Fatal("expected updated Position(30, 40)")
	}
}

// TestEntityBuilder tests the builder pattern for entity creation
func TestEntityBuilder(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := NewComponentRegistry(componentReg)
	store := NewStore(arcStorage, registry)

	// Register components
	Register[Position]()
	Register[Velocity]()
	Register[Health]()

	entityID := types.EntityID{Index: 42, Generation: 1}

	// Build entity with multiple components
	builder := NewEntityBuilder(store)
	Add(builder, Position{X: 100, Y: 200})
	Add(builder, Velocity{DX: 5, DY: 10})
	Add(builder, Health{HP: 100, MaxHP: 100})

	if !builder.Build(entityID, types.Tick(1)) {
		t.Fatal("expected entity build to succeed")
	}

	// Verify all components exist
	if !HasComponent[Position](store, entityID) {
		t.Fatal("expected Position component to exist")
	}
	if !HasComponent[Velocity](store, entityID) {
		t.Fatal("expected Velocity component to exist")
	}
	if !HasComponent[Health](store, entityID) {
		t.Fatal("expected Health component to exist")
	}

	// Verify component values
	pos, _ := GetComponent[Position](store, entityID)
	if pos.X != 100 || pos.Y != 200 {
		t.Fatal("expected correct Position values")
	}

	health, _ := GetComponent[Health](store, entityID)
	if health.HP != 100 {
		t.Fatal("expected correct Health values")
	}
}

// TestComponentModifier tests the modifier chain API
func TestComponentModifier(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := NewComponentRegistry(componentReg)
	store := NewStore(arcStorage, registry)

	// Register components
	Register[Position]()
	Register[Velocity]()

	entityID := types.EntityID{Index: 5, Generation: 1}

	// Create entity
	builder := NewEntityBuilder(store)
	Add(builder, Position{X: 1, Y: 2})
	Add(builder, Velocity{DX: 0, DY: 0})
	builder.Build(entityID, types.Tick(1))

	// Modify using chain
	modifier := NewComponentModifier(store, entityID)
	Set(modifier, Position{X: 10, Y: 20})
	Set(modifier, Velocity{DX: 1, DY: 1})

	if modifier.IsFailed() {
		t.Fatal("expected modifier operations to succeed")
	}

	// Verify
	pos, _ := Get[Position](modifier)
	if pos.X != 10 {
		t.Fatalf("expected Position.X=10, got %f", pos.X)
	}

	vel, _ := Get[Velocity](modifier)
	if vel.DX != 1 {
		t.Fatalf("expected Velocity.DX=1, got %f", vel.DX)
	}
}

// TestQuery tests the query builder API
func TestQuery(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := NewComponentRegistry(componentReg)
	store := NewStore(arcStorage, registry)

	// Register components
	Register[Position]()
	Register[Velocity]()
	Register[Health]()

	// Create entities with different component combinations
	e1 := types.EntityID{Index: 1, Generation: 1}
	builder1 := NewEntityBuilder(store)
	Add(builder1, Position{X: 1, Y: 1})
	Add(builder1, Velocity{DX: 0, DY: 0})
	builder1.Build(e1, types.Tick(1))

	e2 := types.EntityID{Index: 2, Generation: 1}
	builder2 := NewEntityBuilder(store)
	Add(builder2, Position{X: 2, Y: 2})
	Add(builder2, Health{HP: 50, MaxHP: 100})
	builder2.Build(e2, types.Tick(1))

	e3 := types.EntityID{Index: 3, Generation: 1}
	builder3 := NewEntityBuilder(store)
	Add(builder3, Position{X: 3, Y: 3})
	builder3.Build(e3, types.Tick(1))

	// Query for entities with Position AND Velocity
	query1 := NewQuery(store)
	With[Position](query1)
	With[Velocity](query1)
	results1 := query1.Execute()
	if len(results1) != 1 {
		t.Fatalf("expected 1 entity with Position+Velocity, got %d", len(results1))
	}

	// Query for entities with Position AND Health
	query2 := NewQuery(store)
	With[Position](query2)
	With[Health](query2)
	results2 := query2.Execute()
	if len(results2) != 1 {
		t.Fatalf("expected 1 entity with Position+Health, got %d", len(results2))
	}

	// Query for entities with ONLY Position (should get only e3)
	query3 := NewQuery(store)
	With[Position](query3)
	results3 := query3.Execute()
	if len(results3) != 1 {
		t.Fatalf("expected 1 entity with only Position, got %d", len(results3))
	}
}

// TestMultipleEntities tests working with multiple entities
func TestMultipleEntities(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	registry := NewComponentRegistry(componentReg)
	store := NewStore(arcStorage, registry)

	Register[Position]()
	Register[Velocity]()

	// Create multiple entities
	for i := 0; i < 5; i++ {
		entityID := types.EntityID{Index: uint32(i), Generation: 1}
		builder := NewEntityBuilder(store)
		Add(builder, Position{X: float32(i * 10), Y: float32(i * 20)})
		Add(builder, Velocity{DX: float32(i), DY: float32(i * 2)})
		if !builder.Build(entityID, types.Tick(1)) {
			t.Fatalf("expected entity %d creation to succeed", i)
		}
	}

	// Query all entities
	query := NewQuery(store)
	With[Position](query)
	With[Velocity](query)
	results := query.Execute()
	if len(results) != 5 {
		t.Fatalf("expected 5 entities, got %d", len(results))
	}

	// Verify entity count
	if store.GetArchetypeStorage().EntityCount() != 5 {
		t.Fatalf("expected 5 entities total, got %d", store.GetArchetypeStorage().EntityCount())
	}
}
