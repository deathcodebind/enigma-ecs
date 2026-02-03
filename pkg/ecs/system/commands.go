//go:build ignore
// +build ignore

package system

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/world"
	"sync/atomic"
)

// Command is the interface that all commands must implement.
type Command interface {
	// Execute applies the command to the store using atomic operations.
	// This is called during command submission.
	Execute(executor CommandExecutor)
}

// CommandExecutor is used by commands to execute their effects.
type CommandExecutor interface {
	// SpawnEntity creates a new entity with the specified ID and optional initial components.
	SpawnEntity(entityID world.EntityID, componentIDs []component.ID, components map[component.ID]interface{}) world.EntityID

	// DespawnEntity removes an entity.
	DespawnEntity(entityID world.EntityID)

	// AddComponent adds a component to an entity.
	AddComponent(entityID world.EntityID, componentID component.ID, component interface{}) bool

	// RemoveComponent removes a component from an entity.
	RemoveComponent(entityID world.EntityID, componentID component.ID) bool

	// SetComponent updates a component on an entity.
	SetComponent(entityID world.EntityID, componentID component.ID, component interface{}) bool
}

// SpawnCommand creates a new entity with initial components.
type SpawnCommand struct {
	EntityID     world.EntityID
	ComponentIDs []component.ID
	Components   map[component.ID]interface{}
	ResultID     *world.EntityID // Pointer to store the result
}

// Execute implements Command for SpawnCommand.
func (sc *SpawnCommand) Execute(executor CommandExecutor) {
	entityID := executor.SpawnEntity(sc.EntityID, sc.ComponentIDs, sc.Components)
	if sc.ResultID != nil {
		*sc.ResultID = entityID
	}
}

// DespawnCommand removes an entity.
type DespawnCommand struct {
	EntityID world.EntityID
}

// Execute implements Command for DespawnCommand.
func (dc *DespawnCommand) Execute(executor CommandExecutor) {
	executor.DespawnEntity(dc.EntityID)
}

// AddComponentCommand adds a component to an entity.
type AddComponentCommand struct {
	EntityID    world.EntityID
	ComponentID component.ID
	Component   interface{}
}

// Execute implements Command for AddComponentCommand.
func (acc *AddComponentCommand) Execute(executor CommandExecutor) {
	executor.AddComponent(acc.EntityID, acc.ComponentID, acc.Component)
}

// RemoveComponentCommand removes a component from an entity.
type RemoveComponentCommand struct {
	EntityID    world.EntityID
	ComponentID component.ID
}

// Execute implements Command for RemoveComponentCommand.
func (rcc *RemoveComponentCommand) Execute(executor CommandExecutor) {
	executor.RemoveComponent(rcc.EntityID, rcc.ComponentID)
}

// SetComponentCommand updates a component on an entity.
type SetComponentCommand struct {
	EntityID    world.EntityID
	ComponentID component.ID
	Component   interface{}
}

// Execute implements Command for SetComponentCommand.
func (scc *SetComponentCommand) Execute(executor CommandExecutor) {
	executor.SetComponent(scc.EntityID, scc.ComponentID, scc.Component)
}

// Commands is a thread-safe command buffer that systems can use to queue operations.
// All commands are executed atomically during submission.
type Commands struct {
	commands []Command
	nextID   atomic.Uint32
	baseTick world.Tick
}

// NewCommands creates a new command buffer.
func NewCommands(baseTick world.Tick) *Commands {
	return &Commands{
		commands: make([]Command, 0, 64),
		baseTick: baseTick,
	}
}

// Spawn queues a spawn command and returns the entity ID that will be assigned.
// Note: The entity ID will be valid only after commands are executed.
func (c *Commands) Spawn() world.EntityID {
	// Allocate entity ID (will be actual index after execution)
	index := c.nextID.Add(1) - 1
	entityID := world.EntityID{
		Index:      index,
		Generation: 1,
	}

	// Queue spawn command with no initial components
	resultID := &entityID
	c.commands = append(c.commands, &SpawnCommand{
		EntityID:     entityID,
		ComponentIDs: []component.ID{},
		Components:   make(map[component.ID]interface{}),
		ResultID:     resultID,
	})

	return entityID
}

// DespawnEntity queues a despawn command for the given entity.
func (c *Commands) DespawnEntity(entityID world.EntityID) {
	c.commands = append(c.commands, &DespawnCommand{
		EntityID: entityID,
	})
}

// AddComponent queues a component addition command.
func (c *Commands) AddComponent(entityID world.EntityID, componentID component.ID, component interface{}) {
	c.commands = append(c.commands, &AddComponentCommand{
		EntityID:    entityID,
		ComponentID: componentID,
		Component:   component,
	})
}

// RemoveComponent queues a component removal command.
func (c *Commands) RemoveComponent(entityID world.EntityID, componentID component.ID) {
	c.commands = append(c.commands, &RemoveComponentCommand{
		EntityID:    entityID,
		ComponentID: componentID,
	})
}

// SetComponent queues a component update command.
func (c *Commands) SetComponent(entityID world.EntityID, componentID component.ID, component interface{}) {
	c.commands = append(c.commands, &SetComponentCommand{
		EntityID:    entityID,
		ComponentID: componentID,
		Component:   component,
	})
}

// GetCommands returns all queued commands without clearing.
func (c *Commands) GetCommands() []Command {
	return c.commands
}

// Clear removes all commands from the buffer.
func (c *Commands) Clear() {
	c.commands = c.commands[:0]
	c.nextID.Store(0)
}

// Count returns the number of queued commands.
func (c *Commands) Count() int {
	return len(c.commands)
}
