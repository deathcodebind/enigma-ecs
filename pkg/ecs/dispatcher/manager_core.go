package dispatcher

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// SystemManager executes systems and manages command submission.
type SystemManager struct {
	world   *world.World
	systems []system.System
	mu      sync.Mutex
}

// NewSystemManager creates a new system manager with a world.
func NewSystemManager(w *world.World) *SystemManager {
	return &SystemManager{
		world:   w,
		systems: make([]system.System, 0),
	}
}

// NewSystemManagerFromStore creates a system manager from a store (deprecated, use NewSystemManager with World).
func NewSystemManagerFromStore(s *store.Store) *SystemManager {
	w := world.NewWorldFromStore(s)
	return NewSystemManager(w)
}

// AddSystem adds a system to be executed.
func (sm *SystemManager) AddSystem(sys system.System) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.systems = append(sm.systems, sys)
}

// GetWorld returns the associated world.
func (sm *SystemManager) GetWorld() *world.World {
	return sm.world
}

// ExecuteSystemsAndCommit executes all systems in order and commits their commands.
// Returns the new tick after command submission.
func (sm *SystemManager) ExecuteSystemsAndCommit(tick world.Tick) world.Tick {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.world.SetTick(tick)

	// Create a command buffer for all systems
	commands := command.NewCommands(tick)
	queryCtx := system.NewQueryContext(sm.world.ComponentStore())
	ctx := &system.Context{Commands: commands, Query: queryCtx, Event: nil}

	// Execute all systems
	for _, sys := range sm.systems {
		sys.Run(ctx)
	}

	// Submit all commands
	sm.submitCommands(commands, tick)

	// Increment tick for next frame
	return sm.world.NextTick()
}

// submitCommands executes all queued commands.
func (sm *SystemManager) submitCommands(commands *command.Commands, tick world.Tick) {
	executor := &commandExecutor{
		world: sm.world,
		tick:  tick,
	}

	for _, cmd := range commands.GetCommands() {
		cmd.Execute(executor)
	}
}

// commandExecutor implements CommandExecutor.
type commandExecutor struct {
	world *world.World
	tick  world.Tick
}

// SpawnEntity implements CommandExecutor.
func (ce *commandExecutor) SpawnEntity(entityID world.EntityID, componentIDs []component.ID, components map[component.ID]interface{}) world.EntityID {
	return ce.world.SpawnEntityWithID(entityID, componentIDs, components)
}

// DespawnEntity implements CommandExecutor.
func (ce *commandExecutor) DespawnEntity(entityID world.EntityID) {
	ce.world.DespawnEntity(entityID)
}

// AddComponent implements CommandExecutor.
func (ce *commandExecutor) AddComponent(entityID world.EntityID, componentID component.ID, comp interface{}) bool {
	arcStorage := ce.world.GetArchetypeStorage()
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
	arcStorage := ce.world.GetArchetypeStorage()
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
	return ce.world.GetArchetypeStorage().SetComponent(entityID, componentID, comp)
}

// SystemStage represents a group of systems that execute together.
type SystemStage struct {
	name    string
	systems []system.System
}

// NewSystemStage creates a new stage.
func NewSystemStage(name string) *SystemStage {
	return &SystemStage{
		name:    name,
		systems: make([]system.System, 0),
	}
}

// AddSystem adds a system to this stage.
func (ss *SystemStage) AddSystem(sys system.System) {
	ss.systems = append(ss.systems, sys)
}

// GetSystems returns all systems in this stage.
func (ss *SystemStage) GetSystems() []system.System {
	return ss.systems
}

// GetName returns the name of this stage.
func (ss *SystemStage) GetName() string {
	return ss.name
}

// Dispatcher orchestrates the execution of stages and systems.
type Dispatcher struct {
	world      *world.World
	eventWriter *event.EventWriter
	stages     []*SystemStage
	stageIndex map[string]*SystemStage
	systems    map[string]*systemEntry
	orderSeq   int
	mu         sync.Mutex
}

// NewDispatcher creates a new dispatcher with a world.
func NewDispatcher(w *world.World) *Dispatcher {
	return &Dispatcher{
		world:      w,
		stages:     make([]*SystemStage, 0),
		stageIndex: make(map[string]*SystemStage),
		systems:    make(map[string]*systemEntry),
	}
}

// SetEventWriter sets the event writer used by systems.
func (d *Dispatcher) SetEventWriter(w *event.EventWriter) {
	d.eventWriter = w
}

// NewDispatcherFromStore creates a new dispatcher from a store (deprecated, use NewDispatcher with World).
func NewDispatcherFromStore(s *store.Store) *Dispatcher {
	w := world.NewWorldFromStore(s)
	return NewDispatcher(w)
}

// AddStage adds a new stage to the dispatcher.
func (d *Dispatcher) AddStage(stage *SystemStage) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.addStageLocked(stage)
}

// RegisterStage creates or returns an existing stage by name.
func (d *Dispatcher) RegisterStage(name string) *SystemStage {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.registerStageLocked(name)
}

func (d *Dispatcher) addStageLocked(stage *SystemStage) {
	if stage == nil {
		return
	}
	if _, exists := d.stageIndex[stage.name]; exists {
		return
	}
	d.stages = append(d.stages, stage)
	d.stageIndex[stage.name] = stage
}

func (d *Dispatcher) registerStageLocked(name string) *SystemStage {
	if stage, ok := d.stageIndex[name]; ok {
		return stage
	}
	stage := NewSystemStage(name)
	d.stages = append(d.stages, stage)
	d.stageIndex[name] = stage
	return stage
}

// RegisterSystem registers a system by id and returns a handle for ordering.
func (d *Dispatcher) RegisterSystem(id string, sys system.System) *SystemHandle {
	d.mu.Lock()
	defer d.mu.Unlock()
	entry := d.systems[id]
	if entry == nil {
		entry = &systemEntry{id: id, order: d.orderSeq}
		d.orderSeq++
		d.systems[id] = entry
	}
	if sys != nil {
		entry.sys = sys
	}
	return &SystemHandle{dispatcher: d, id: id}
}

// Update executes all stages and their systems for one tick.
func (d *Dispatcher) Update() {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Run global systems in parallel with all stages
	globalEntries := d.collectStageEntries(globalStageName)
	var wg sync.WaitGroup
	if len(globalEntries) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.executeEntries(globalEntries)
		}()
	}

	for _, stage := range d.stages {
		before := d.collectStageEntries(beforeStageName(stage.name))
		stageEntries := d.collectStageEntries(stage.name)
		after := d.collectStageEntries(afterStageName(stage.name))
		combined := append(before, stageEntries...)
		combined = append(combined, d.wrapStageSystems(stage)...)
		d.executeEntries(combined)
		d.executeEntries(after)
	}

	if len(globalEntries) > 0 {
		wg.Wait()
	}

	d.world.NextTick()
}

// executeEntries executes systems with ordering and parallel batches.
func (d *Dispatcher) executeEntries(entries []*systemEntry) {
	if len(entries) == 0 {
		return
	}
	log.Trace("ecs.dispatcher", "Executing system entries", "count", len(entries), "currentTick", d.world.CurrentTick())
	defer log.BeginScope("ecs.dispatcher")()

	batches := buildBatches(entries)
	queryCtx := system.NewQueryContext(d.world.ComponentStore())
	for batchIdx, batch := range batches {
		if len(batch) == 0 {
			continue
		}
		log.Trace("ecs.dispatcher", "Executing batch", "batchIndex", batchIdx, "systemCount", len(batch))
		buffers := make([]*command.Commands, len(batch))
		var wg sync.WaitGroup
		for i, entry := range batch {
			if entry.sys == nil {
				continue
			}
			buf := command.NewCommands(d.world.CurrentTick())
			buffers[i] = buf
			ctx := &system.Context{Commands: buf, Query: queryCtx, Events: d.eventWriter, Event: nil}
			wg.Add(1)
			go func(s system.System, c *system.Context) {
				defer wg.Done()
				s.Run(c)
			}(entry.sys, ctx)
		}
		wg.Wait()

		executor := &commandExecutor{world: d.world, tick: d.world.CurrentTick()}
		for _, buf := range buffers {
			if buf == nil {
				continue
			}
			for _, cmd := range buf.GetCommands() {
				cmd.Execute(executor)
			}
		}
	}
}

// executeEntriesSerial executes systems serially (no parallel batches).
// This is useful for Startup stage where dependencies on shared resources need strict ordering.
func (d *Dispatcher) executeEntriesSerial(entries []*systemEntry) {
	if len(entries) == 0 {
		return
	}
	log.Trace("ecs.dispatcher", "Executing system entries (serial)", "count", len(entries), "currentTick", d.world.CurrentTick())
	defer log.BeginScope("ecs.dispatcher")()

	// Sort by order but execute serially without batching
	sort.Slice(entries, func(i, j int) bool { return entries[i].order < entries[j].order })
	
	queryCtx := system.NewQueryContext(d.world.ComponentStore())
	executor := &commandExecutor{world: d.world, tick: d.world.CurrentTick()}
	
	for _, entry := range entries {
		if entry.sys == nil {
			continue
		}
		
		buf := command.NewCommands(d.world.CurrentTick())
		ctx := &system.Context{Commands: buf, Query: queryCtx, Events: d.eventWriter, Event: nil}
		
		// Execute directly without goroutine
		entry.sys.Run(ctx)
		
		// Execute commands immediately
		for _, cmd := range buf.GetCommands() {
			cmd.Execute(executor)
		}
	}
}

// GetCurrentTick returns the current tick.
func (d *Dispatcher) GetCurrentTick() world.Tick {
	return d.world.CurrentTick()
}

// GetWorld returns the associated world.
func (d *Dispatcher) GetWorld() *world.World {
	return d.world
}

const globalStageName = "__global__"

func beforeStageName(stage string) string {
	return "__before:" + stage
}

func afterStageName(stage string) string {
	return "__after:" + stage
}

type systemEntry struct {
	id          string
	sys         system.System
	stage       string
	beforeStage string
	afterStage  string
	before      []string
	after       []string
	order       int
}

// SystemHandle provides ordering APIs for a registered system.
type SystemHandle struct {
	dispatcher *Dispatcher
	id         string
}

// InStage assigns the system to a stage.
func (h *SystemHandle) InStage(stage string) *SystemHandle {
	h.dispatcher.mu.Lock()
	defer h.dispatcher.mu.Unlock()
	if entry := h.dispatcher.systems[h.id]; entry != nil {
		entry.stage = stage
	}
	h.dispatcher.registerStageLocked(stage)
	return h
}

// RunBefore declares this system should run before another system or stage.
func (h *SystemHandle) RunBefore(target string) *SystemHandle {
	h.dispatcher.mu.Lock()
	defer h.dispatcher.mu.Unlock()
	if entry := h.dispatcher.systems[h.id]; entry != nil {
		if strings.HasPrefix(target, "stage:") {
			entry.beforeStage = strings.TrimPrefix(target, "stage:")
		} else if h.dispatcher.stageIndex[target] != nil {
			entry.beforeStage = target
		} else {
			entry.before = append(entry.before, target)
		}
	}
	return h
}

// RunAfter declares this system should run after another system or stage.
func (h *SystemHandle) RunAfter(target string) *SystemHandle {
	h.dispatcher.mu.Lock()
	defer h.dispatcher.mu.Unlock()
	if entry := h.dispatcher.systems[h.id]; entry != nil {
		if strings.HasPrefix(target, "stage:") {
			entry.afterStage = strings.TrimPrefix(target, "stage:")
		} else if h.dispatcher.stageIndex[target] != nil {
			entry.afterStage = target
		} else {
			entry.after = append(entry.after, target)
		}
	}
	return h
}

// RunBeforeSystem declares this system should run before another system handle.
func (h *SystemHandle) RunBeforeSystem(target *SystemHandle) *SystemHandle {
	if target == nil {
		return h
	}
	return h.RunBefore(target.id)
}

// RunAfterSystem declares this system should run after another system handle.
func (h *SystemHandle) RunAfterSystem(target *SystemHandle) *SystemHandle {
	if target == nil {
		return h
	}
	return h.RunAfter(target.id)
}

func (d *Dispatcher) collectStageEntries(stage string) []*systemEntry {
	entries := make([]*systemEntry, 0)
	for _, entry := range d.systems {
		stageName := entry.stage
		if entry.beforeStage != "" {
			stageName = beforeStageName(entry.beforeStage)
		} else if entry.afterStage != "" {
			stageName = afterStageName(entry.afterStage)
		}
		if stageName == "" {
			stageName = globalStageName
		}
		if stageName == stage {
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].order < entries[j].order })
	return entries
}

func (d *Dispatcher) wrapStageSystems(stage *SystemStage) []*systemEntry {
	entries := make([]*systemEntry, 0, len(stage.systems))
	for i, sys := range stage.systems {
		entries = append(entries, &systemEntry{
			id:    stage.name + "#" + strconv.Itoa(i),
			sys:   sys,
			order: i,
		})
	}
	return entries
}

func buildBatches(entries []*systemEntry) [][]*systemEntry {
	if len(entries) == 0 {
		return nil
	}
	index := make(map[string]*systemEntry, len(entries))
	for _, e := range entries {
		index[e.id] = e
	}

	indegree := make(map[string]int, len(entries))
	edges := make(map[string][]string, len(entries))
	for _, e := range entries {
		indegree[e.id] = 0
	}

	for _, e := range entries {
		for _, b := range e.before {
			if _, ok := index[b]; ok {
				edges[e.id] = append(edges[e.id], b)
				indegree[b]++
			}
		}
		for _, a := range e.after {
			if _, ok := index[a]; ok {
				edges[a] = append(edges[a], e.id)
				indegree[e.id]++
			}
		}
	}

	remaining := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		remaining[e.id] = struct{}{}
	}

	batches := make([][]*systemEntry, 0)
	for len(remaining) > 0 {
		batch := make([]*systemEntry, 0)
		for id := range remaining {
			if indegree[id] == 0 {
				batch = append(batch, index[id])
			}
		}
		if len(batch) == 0 {
			// cycle detected, fallback to remaining in order
			fallback := make([]*systemEntry, 0, len(remaining))
			for id := range remaining {
				fallback = append(fallback, index[id])
			}
			sort.Slice(fallback, func(i, j int) bool { return fallback[i].order < fallback[j].order })
			batches = append(batches, fallback)
			break
		}

		sort.Slice(batch, func(i, j int) bool { return batch[i].order < batch[j].order })
		batches = append(batches, batch)
		for _, e := range batch {
			delete(remaining, e.id)
			for _, to := range edges[e.id] {
				indegree[to]--
			}
		}
	}

	return batches
}

// GetStore returns the underlying component store.
func (d *Dispatcher) GetStore() *store.Store {
	return d.world.ComponentStore()
}

// GetStage 获取指定名称的 stage
func (d *Dispatcher) GetStage(name string) *SystemStage {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.stageIndex[name]
}

// UpdateWithStageName 仅执行指定 stage 的系统（不推进 tick）
func (d *Dispatcher) UpdateWithStageName(stageName string) {
	d.UpdateWithStageNameAndTick(stageName, false)
}

// UpdateWithStageNameSerial 仅执行指定 stage 的系统（串行，不推进 tick）
func (d *Dispatcher) UpdateWithStageNameSerial(stageName string) {
	d.UpdateWithStageNameAndTickSerial(stageName, false)
}

// UpdateWithStageNameAndTick 仅执行指定 stage 的系统，可选择是否推进 tick
// advanceTick: 是否在执行后推进到下一个 tick（通常只在 PostUpdate 之后调用）
func (d *Dispatcher) UpdateWithStageNameAndTick(stageName string, advanceTick bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	stage, ok := d.stageIndex[stageName]
	if !ok {
		return
	}

	// 执行 before stage
	before := d.collectStageEntries(beforeStageName(stageName))
	d.executeEntries(before)

	// 执行 stage 本身
	stageEntries := d.collectStageEntries(stageName)
	combined := append(stageEntries, d.wrapStageSystems(stage)...)
	d.executeEntries(combined)

	// 执行 after stage
	after := d.collectStageEntries(afterStageName(stageName))
	d.executeEntries(after)

	if advanceTick {
		d.world.NextTick()
	}
}

// UpdateWithStageNameAndTickSerial 仅执行指定 stage 的系统（串行），可选择是否推进 tick
func (d *Dispatcher) UpdateWithStageNameAndTickSerial(stageName string, advanceTick bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	stage, ok := d.stageIndex[stageName]
	if !ok {
		return
	}

	// 执行 before stage（串行）
	before := d.collectStageEntries(beforeStageName(stageName))
	d.executeEntriesSerial(before)

	// 执行 stage 本身（串行）
	stageEntries := d.collectStageEntries(stageName)
	combined := append(stageEntries, d.wrapStageSystems(stage)...)
	d.executeEntriesSerial(combined)

	// 执行 after stage（串行）
	after := d.collectStageEntries(afterStageName(stageName))
	d.executeEntriesSerial(after)

	if advanceTick {
		d.world.NextTick()
	}
}
