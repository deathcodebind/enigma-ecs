//go:build ignore
// +build ignore

package dispatcher

import (
	"enigma-ecs/pkg/ecs/archetype"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"
	"testing"
)

// Test components
type Position struct {
	X, Y float32
}

type Velocity struct {
	DX, DY float32
}

// TestCommands tests the command buffer
func TestCommands(t *testing.T) {
	commands := command.NewCommands(world.Tick(1))

	// Test spawn
	e1 := commands.Spawn()
	if e1.Index != 0 {
		t.Fatalf("expected index 0, got %d", e1.Index)
	}

	e2 := commands.Spawn()
	if e2.Index != 1 {
		t.Fatalf("expected index 1, got %d", e2.Index)
	}

	// Test command count
	if commands.Count() != 2 {
		t.Fatalf("expected 2 commands, got %d", commands.Count())
	}

	// Test clear
	commands.Clear()
	if commands.Count() != 0 {
		t.Fatal("expected commands to be cleared")
	}
}

// TestSystemExecution tests basic system execution
func TestSystemExecution(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	s := store.NewStore(arcStorage, store.NewComponentRegistry(componentReg))

	// Register components
	store.Register[Position]()
	store.Register[Velocity]()

	posID := store.GetID[Position]()
	velID := store.GetID[Velocity]()

	// Create a simple system
	var spawnedEntity world.EntityID
	testSystem := system.SystemFunc(func(commands *command.Commands) {
		// Spawn an entity
		entity := commands.Spawn()
		spawnedEntity = entity

		// Add components via commands
		commands.AddComponent(entity, posID, Position{X: 10, Y: 20})
		commands.AddComponent(entity, velID, Velocity{DX: 1, DY: 2})
	})

	// Execute system
	manager := NewSystemManagerFromStore(s)
	manager.AddSystem(testSystem)
	manager.ExecuteSystemsAndCommit(world.Tick(1))

	// Verify entity was created and has components
	if !s.EntityExists(spawnedEntity) {
		t.Fatal("expected spawned entity to exist")
	}

	pos, ok := store.GetComponent[Position](s, spawnedEntity)
	if !ok {
		t.Fatal("expected Position component")
	}
	if pos.X != 10 || pos.Y != 20 {
		t.Fatalf("expected Position(10,20), got Position(%f,%f)", pos.X, pos.Y)
	}

	vel, ok := store.GetComponent[Velocity](s, spawnedEntity)
	if !ok {
		t.Fatal("expected Velocity component")
	}
	if vel.DX != 1 || vel.DY != 2 {
		t.Fatalf("expected Velocity(1,2), got Velocity(%f,%f)", vel.DX, vel.DY)
	}
}

// TestDispatcher tests the dispatcher with stages
func TestDispatcher(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	s := store.NewStore(arcStorage, store.NewComponentRegistry(componentReg))

	// Register components
	store.Register[Position]()
	store.Register[Velocity]()

	posID := store.GetID[Position]()
	velID := store.GetID[Velocity]()

	// Create dispatcher
	dispatcher := NewDispatcherFromStore(s)

	// Create spawn stage
	spawnStage := NewSystemStage("spawn")
	var entities []world.EntityID
	spawnStage.AddSystem(system.SystemFunc(func(commands *command.Commands) {
		for i := 0; i < 3; i++ {
			entity := commands.Spawn()
			entities = append(entities, entity)
			commands.AddComponent(entity, posID, Position{X: float32(i * 10), Y: float32(i * 20)})
		}
	}))
	dispatcher.AddStage(spawnStage)

	// Create update stage
	updateStage := NewSystemStage("update")
	updateStage.AddSystem(system.SystemFunc(func(commands *command.Commands) {
		// In a real system, would iterate over entities
		// For now, just add velocity
		for _, entity := range entities {
			commands.AddComponent(entity, velID, Velocity{DX: 1, DY: 1})
		}
	}))
	dispatcher.AddStage(updateStage)

	// Update
	dispatcher.Update()

	// Verify
	if dispatcher.GetCurrentTick() != 1 {
		t.Fatalf("expected tick 1, got %d", dispatcher.GetCurrentTick())
	}

	if len(entities) != 3 {
		t.Fatalf("expected 3 entities, got %d", len(entities))
	}

	for _, entity := range entities {
		if !s.EntityExists(entity) {
			t.Fatal("expected entity to exist")
		}

		pos, ok := store.GetComponent[Position](s, entity)
		if !ok {
			t.Fatal("expected Position component")
		}

		vel, ok := store.GetComponent[Velocity](s, entity)
		if !ok {
			t.Fatal("expected Velocity component")
		}

		if vel.DX != 1 || vel.DY != 1 {
			t.Fatalf("expected Velocity(1,1), got Velocity(%f,%f)", vel.DX, vel.DY)
		}

		_ = pos
	}
}

// TestCommandChaining tests executing multiple commands in sequence
func TestCommandChaining(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := archetype.NewArchetypeStorage(componentReg)
	s := store.NewStore(arcStorage, store.NewComponentRegistry(componentReg))

	store.Register[Position]()
	posID := store.GetID[Position]()

	// System that spawns then updates in same tick
	sys := system.SystemFunc(func(commands *command.Commands) {
		entity1 := commands.Spawn()
		commands.AddComponent(entity1, posID, Position{X: 1, Y: 1})

		entity2 := commands.Spawn()
		commands.AddComponent(entity2, posID, Position{X: 2, Y: 2})

		// Update first entity
		commands.SetComponent(entity1, posID, Position{X: 10, Y: 10})
	})

	manager := NewSystemManagerFromStore(s)
	manager.AddSystem(sys)
	manager.ExecuteSystemsAndCommit(world.Tick(1))

	// Get all entities
	query := store.NewQuery(s)
	store.With[Position](query)
	entities := query.Execute()

	if len(entities) != 2 {
		t.Fatalf("expected 2 entities, got %d", len(entities))
	}

	// Verify state
	entityCount := 0
	for _, entity := range entities {
		pos, ok := store.GetComponent[Position](s, entity)
		if ok {
			entityCount++
			// One should be (10, 10) and one should be (2, 2)
			if (pos.X == 10 && pos.Y == 10) || (pos.X == 2 && pos.Y == 2) {
				// OK
			} else {
				t.Fatalf("unexpected position: (%f, %f)", pos.X, pos.Y)
			}
		}
	}

	if entityCount != 2 {
		t.Fatalf("expected to find 2 entities with Position, got %d", entityCount)
	}
}//go:build ignore
// +build ignore

package dispatcher
package dispatcher

import (
	"enigma-ecs/pkg/ecs/archetype"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"




























































































































































































































}	}		t.Fatalf("expected to find 2 entities with Position, got %d", entityCount)	if entityCount != 2 {	}		}			}				t.Fatalf("unexpected position: (%f, %f)", pos.X, pos.Y)			} else {				// OK			if (pos.X == 10 && pos.Y == 10) || (pos.X == 2 && pos.Y == 2) {			// One should be (10, 10) and one should be (2, 2)			entityCount++		if ok {		pos, ok := store.GetComponent[Position](s, entity)	for _, entity := range entities {	entityCount := 0	// Verify state	}		t.Fatalf("expected 2 entities, got %d", len(entities))	if len(entities) != 2 {	entities := query.Execute()	store.With[Position](query)	query := store.NewQuery(s)	// Get all entities	manager.ExecuteSystemsAndCommit(world.Tick(1))	manager.AddSystem(sys)	manager := NewSystemManager(s)	})		commands.SetComponent(entity1, posID, Position{X: 10, Y: 10})		// Update first entity		commands.AddComponent(entity2, posID, Position{X: 2, Y: 2})		entity2 := commands.Spawn()		commands.AddComponent(entity1, posID, Position{X: 1, Y: 1})		entity1 := commands.Spawn()	sys := system.SystemFunc(func(commands *command.Commands) {	// System that spawns then updates in same tick	posID := store.GetID[Position]()	store.Register[Position]()	s := store.NewStore(arcStorage, store.NewComponentRegistry(componentReg))	arcStorage := archetype.NewArchetypeStorage(componentReg)	componentReg := component.NewTypeRegistry()func TestCommandChaining(t *testing.T) {// TestCommandChaining tests executing multiple commands in sequence}	}		_ = pos		}			t.Fatalf("expected Velocity(1,1), got Velocity(%f,%f)", vel.DX, vel.DY)		if vel.DX != 1 || vel.DY != 1 {		}			t.Fatal("expected Velocity component")		if !ok {		vel, ok := store.GetComponent[Velocity](s, entity)		}			t.Fatal("expected Position component")		if !ok {		pos, ok := store.GetComponent[Position](s, entity)		}			t.Fatal("expected entity to exist")		if !s.EntityExists(entity) {	for _, entity := range entities {	}		t.Fatalf("expected 3 entities, got %d", len(entities))	if len(entities) != 3 {	}		t.Fatalf("expected tick 1, got %d", dispatcher.GetCurrentTick())	if dispatcher.GetCurrentTick() != 1 {	// Verify	dispatcher.Update()	// Update	dispatcher.AddStage(updateStage)	}))		}			commands.AddComponent(entity, velID, Velocity{DX: 1, DY: 1})		for _, entity := range entities {		// For now, just add velocity		// In a real system, would iterate over entities	updateStage.AddSystem(system.SystemFunc(func(commands *command.Commands) {	updateStage := NewSystemStage("update")	// Create update stage	dispatcher.AddStage(spawnStage)	}))		}			commands.AddComponent(entity, posID, Position{X: float32(i * 10), Y: float32(i * 20)})			entities = append(entities, entity)			entity := commands.Spawn()		for i := 0; i < 3; i++ {	spawnStage.AddSystem(system.SystemFunc(func(commands *command.Commands) {	var entities []world.EntityID	spawnStage := NewSystemStage("spawn")	// Create spawn stage	dispatcher := NewDispatcher(s)	// Create dispatcher	velID := store.GetID[Velocity]()	posID := store.GetID[Position]()	store.Register[Velocity]()	store.Register[Position]()	// Register components	s := store.NewStore(arcStorage, store.NewComponentRegistry(componentReg))	arcStorage := archetype.NewArchetypeStorage(componentReg)	componentReg := component.NewTypeRegistry()func TestDispatcher(t *testing.T) {// TestDispatcher tests the dispatcher with stages}	}		t.Fatalf("expected Velocity(1,2), got Velocity(%f,%f)", vel.DX, vel.DY)	if vel.DX != 1 || vel.DY != 2 {	}		t.Fatal("expected Velocity component")	if !ok {	vel, ok := store.GetComponent[Velocity](s, spawnedEntity)	}		t.Fatalf("expected Position(10,20), got Position(%f,%f)", pos.X, pos.Y)	if pos.X != 10 || pos.Y != 20 {	}		t.Fatal("expected Position component")	if !ok {	pos, ok := store.GetComponent[Position](s, spawnedEntity)	}		t.Fatal("expected spawned entity to exist")	if !s.EntityExists(spawnedEntity) {	// Verify entity was created and has components	manager.ExecuteSystemsAndCommit(world.Tick(1))	manager.AddSystem(testSystem)	manager := NewSystemManager(s)	// Execute system	})		commands.AddComponent(entity, velID, Velocity{DX: 1, DY: 2})		commands.AddComponent(entity, posID, Position{X: 10, Y: 20})		// Add components via commands		spawnedEntity = entity		entity := commands.Spawn()		// Spawn an entity	testSystem := system.SystemFunc(func(commands *command.Commands) {	var spawnedEntity world.EntityID	// Create a simple system	velID := store.GetID[Velocity]()	posID := store.GetID[Position]()	store.Register[Velocity]()	store.Register[Position]()	// Register components	s := store.NewStore(arcStorage, store.NewComponentRegistry(componentReg))	arcStorage := archetype.NewArchetypeStorage(componentReg)	componentReg := component.NewTypeRegistry()func TestSystemExecution(t *testing.T) {// TestSystemExecution tests basic system execution}	}		t.Fatal("expected commands to be cleared")	if commands.Count() != 0 {	commands.Clear()	// Test clear	}		t.Fatalf("expected 2 commands, got %d", commands.Count())	if commands.Count() != 2 {	// Test command count	}		t.Fatalf("expected index 1, got %d", e2.Index)	if e2.Index != 1 {	e2 := commands.Spawn()	}		t.Fatalf("expected index 0, got %d", e1.Index)	if e1.Index != 0 {	e1 := commands.Spawn()	// Test spawn	commands := command.NewCommands(world.Tick(1))func TestCommands(t *testing.T) {// TestCommands tests the command buffer}	DX, DY float32type Velocity struct {}	X, Y float32type Position struct {// Test components)	"testing"	"enigma-ecs/pkg/ecs/world"	"enigma-ecs/pkg/ecs/system"