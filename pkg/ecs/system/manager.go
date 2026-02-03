//go:build ignore
// +build ignore

package system

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/world"
	"sync"
)

// SystemManager executes systems and manages command submission.
type SystemManager struct {
	storePtr    *store.Store
	systems     []System
	currentTick world.Tick
	mu          sync.Mutex
}

// NewSystemManager creates a new system manager.
func NewSystemManager(s *store.Store) *SystemManager {
	return &SystemManager{
		storePtr: s,
		systems:  make([]System, 0),
	}
}

// AddSystem adds a system to be executed.
func (sm *SystemManager) AddSystem(sys System) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.systems = append(sm.systems, sys)
}

// ExecuteSystemsAndCommit executes all systems in order and commits their commands.
// Returns the new tick after command submission.
func (sm *SystemManager) ExecuteSystemsAndCommit(tick world.Tick) world.Tick {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.currentTick = tick

	// Create a command buffer for all systems
	commands := NewCommands(tick)

	// Execute all systems
	for _, sys := range sm.systems {
		sys.Run(commands)
	}

	// Submit all commands
	sm.submitCommands(commands, tick)

	// Increment tick for next frame
	return tick + 1
}

// submitCommands executes all queued commands.
func (sm *SystemManager) submitCommands(commands *Commands, tick world.Tick) {
	executor := &commandExecutor{
		storePtr: sm.storePtr,
		tick:     tick,
	}

	for _, cmd := range commands.GetCommands() {
		cmd.Execute(executor)
	}
}

// commandExecutor implements CommandExecutor.
type commandExecutor struct {
	storePtr *store.Store
	tick     world.Tick
}

// SpawnEntity implements CommandExecutor.
func (ce *commandExecutor) SpawnEntity(entityID world.EntityID, componentIDs []component.ID, components map[component.ID]interface{}) world.EntityID {
	arcStorage := ce.storePtr.GetArchetypeStorage()
	arcStorage.AddEntity(entityID, ce.tick, componentIDs, components)
	return entityID
}

// DespawnEntity implements CommandExecutor.
func (ce *commandExecutor) DespawnEntity(entityID world.EntityID) {
	ce.storePtr.RemoveEntity(entityID, ce.tick)
}

// AddComponent implements CommandExecutor.
func (ce *commandExecutor) AddComponent(entityID world.EntityID, componentID component.ID, comp interface{}) bool {
	arcStorage := ce.storePtr.GetArchetypeStorage()
	storage := arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	arch := storage.GetArchetype()
	if arch.Contains(componentID) {
		return storage.SetComponent(entityID, componentID, comp)
	}

	// Migrate entity to new archetype with the additional component
	components := make(map[component.ID]interface{}, len(arch.ComponentIDs)+1)
	componentIDs := make([]component.ID, 0, len(arch.ComponentIDs)+1)
	for _, id := range arch.ComponentIDs {
		components[id] = storage.GetComponent(entityID, id)
		componentIDs = append(componentIDs, id)
	}
	components[componentID] = comp
	componentIDs = append(componentIDs, componentID)

	if !arcStorage.RemoveEntity(entityID, ce.tick) {
		return false
	}
	return arcStorage.AddEntity(entityID, ce.tick, componentIDs, components)
}

// RemoveComponent implements CommandExecutor.
func (ce *commandExecutor) RemoveComponent(entityID world.EntityID, componentID component.ID) bool {
	arcStorage := ce.storePtr.GetArchetypeStorage()
	storage := arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	arch := storage.GetArchetype()
	if !arch.Contains(componentID) {
		return false
	}

	// Build new component set without the removed component
	components := make(map[component.ID]interface{}, len(arch.ComponentIDs)-1)
	componentIDs := make([]component.ID, 0, len(arch.ComponentIDs)-1)
	for _, id := range arch.ComponentIDs {
		if id == componentID {
			continue
		}
		components[id] = storage.GetComponent(entityID, id)
		componentIDs = append(componentIDs, id)
	}

	if !arcStorage.RemoveEntity(entityID, ce.tick) {
		return false
	}
	return arcStorage.AddEntity(entityID, ce.tick, componentIDs, components)
}

// SetComponent implements CommandExecutor.
func (ce *commandExecutor) SetComponent(entityID world.EntityID, componentID component.ID, comp interface{}) bool {
	return ce.storePtr.GetArchetypeStorage().SetComponent(entityID, componentID, comp)
}

// SystemStage represents a group of systems that execute together.
type SystemStage struct {
	name    string
	systems []System
}

// NewSystemStage creates a new stage.
func NewSystemStage(name string) *SystemStage {
	return &SystemStage{
		name:    name,
		systems: make([]System, 0),
	}
}

// AddSystem adds a system to this stage.
func (ss *SystemStage) AddSystem(sys System) {
	ss.systems = append(ss.systems, sys)
}

// GetSystems returns all systems in this stage.
func (ss *SystemStage) GetSystems() []System {
	return ss.systems
}

// GetName returns the name of this stage.
func (ss *SystemStage) GetName() string {
	return ss.name
}

// Dispatcher orchestrates the execution of stages and systems.
type Dispatcher struct {
	storePtr    *store.Store
	stages      []*SystemStage
	currentTick world.Tick
	mu          sync.Mutex
}

// NewDispatcher creates a new dispatcher.
func NewDispatcher(s *store.Store) *Dispatcher {
	return &Dispatcher{
		storePtr: s,
		stages:   make([]*SystemStage, 0),
	}
}

// AddStage adds a new stage to the dispatcher.
func (d *Dispatcher) AddStage(stage *SystemStage) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.stages = append(d.stages, stage)
}

// Update executes all stages and their systems for one tick.
func (d *Dispatcher) Update() {
	d.mu.Lock()
	defer d.mu.Unlock()

	for _, stage := range d.stages {
		d.executeStage(stage)
	}

	d.currentTick++
}

// executeStage executes all systems in a stage.
func (d *Dispatcher) executeStage(stage *SystemStage) {
	// Create a command buffer for this stage
	commands := NewCommands(d.currentTick)

	// Execute all systems in the stage
	for _, sys := range stage.GetSystems() {
		sys.Run(commands)
	}

	// Submit all commands
	executor := &commandExecutor{
		storePtr: d.storePtr,
		tick:     d.currentTick,
	}

	for _, cmd := range commands.GetCommands() {
		cmd.Execute(executor)
	}
}

// GetCurrentTick returns the current tick.
func (d *Dispatcher) GetCurrentTick() world.Tick {
	return d.currentTick
}

// GetStore returns the underlying store.
func (d *Dispatcher) GetStore() *store.Store {
	return d.storePtr
}
