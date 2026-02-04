package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/dispatcher"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/query"
	"enigma-ecs/pkg/ecs/resource"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"reflect"
	"strconv"
	"sync"
)

// AppRunner 定义应用程序运行器的函数签名
// 运行器在主线程中执行，负责控制事件循环和更新调用
type AppRunner func(*Application) error

// Stage 常量定义（参考 flecs 的内置阶段）
const (
	// StartupStageName 启动 stage 名称（仅执行一次）
	StartupStageName = "startup"
	// PreUpdateStageName 更新前准备 stage
	PreUpdateStageName = "pre_update"
	// UpdateStageName 核心逻辑更新 stage
	UpdateStageName = "update"
	// PostUpdateStageName 更新后处理 stage
	PostUpdateStageName = "post_update"
	// RenderExtractStageName 渲染提取阶段（将主世界数据提取到渲染世界）
	RenderExtractStageName = "render_extract"
	// RenderPrepareStageName 渲染准备阶段（准备 GPU 资源）
	RenderPrepareStageName = "render_prepare"
	// RenderQueueStageName 渲染队列阶段（生成绘制命令）
	RenderQueueStageName = "render_queue"
	// RenderStageName 渲染执行阶段（执行绘制命令）
	RenderStageName = "render"
	// PostRenderStageName 渲染后处理 stage
	PostRenderStageName = "post_render"
	// LastStageName 最后清理 stage
	LastStageName = "last"
)

// Application 是整个 ECS 系统的主要入口点，集成了所有功能。
type Application struct {
	world        *world.World
	dispatcher   *dispatcher.Dispatcher
	systemMgr    *dispatcher.SystemManager
	sysSeq       int
	observer     *event.Observer
	exitChan     chan struct{}
	exitOnce     sync.Once
	debugEnabled bool // 是否启用调试日志
	eventWriter  *event.EventWriter
	eventReader  *event.EventReader
	time         *Time // 全局时间资源（内部维护）
	runner       AppRunner // 自定义应用运行器
	runnerMu     sync.Mutex // 保护 runner 的锁
	windowConfig WindowConfig // 窗口配置
	windowCfgMu  sync.Mutex // 保护 windowConfig 的锁
	
	// 强引用关键资源，防止 GC 回收
	window *Window // 保持对 Window 对象的强引用，确保其不被 GC 释放
}

// NewApplication 创建一个新的应用实例。
func NewApplication() *Application {
	w := world.NewWorld()
	d := dispatcher.NewDispatcher(w)
	sm := dispatcher.NewSystemManager(w)
	obs := event.NewObserver()
	writer, reader := event.NewEventStream(128)
	d.SetEventWriter(writer)
	
	// Time 资源现在通过 TimePlugin 注册
	// 如果用户使用 DefaultPlugins() 或手动添加 TimePlugin，Time 资源会自动注册

	return &Application{
		world:        w,
		dispatcher:   d,
		systemMgr:    sm,
		observer:     obs,
		exitChan:     make(chan struct{}),
		debugEnabled: false, // 默认不启用调试日志
		eventWriter:  writer,
		eventReader:  reader,
		time:         nil, // Time 现在通过插件初始化
		runner:       nil, // 使用默认 runner
		windowConfig: DefaultWindowConfig(), // 默认窗口配置
	}
}

// GetWorld 返回关联的 World。
func (app *Application) GetWorld() *world.World {
	return app.world
}

// GetCurrentTick 返回当前 tick。
func (app *Application) GetCurrentTick() world.Tick {
	return app.world.CurrentTick()
}

// AddSystem 添加一个系统。
func (app *Application) AddSystem(sys system.System) {
	app.RegisterSys(sys)
}

// RegisterStage registers a stage by name.
func (app *Application) RegisterStage(name string) *dispatcher.SystemStage {
	return app.dispatcher.RegisterStage(name)
}

// RegisterSys registers a system and returns a handle for ordering.
// The system is registered as global by default and runs in parallel with all stages.
func (app *Application) RegisterSys(sys system.System) *dispatcher.SystemHandle {
	app.sysSeq++
	id := "sys#" + strconv.Itoa(app.sysSeq)
	return app.dispatcher.RegisterSystem(id, sys)
}

// AddSystemStage 添加一个系统阶段到 dispatcher。
func (app *Application) AddSystemStage(stage *dispatcher.SystemStage) {
	app.dispatcher.AddStage(stage)
}

// Update 执行一个更新周期（使用 SystemManager）。
func (app *Application) Update() world.Tick {
	app.dispatcher.Update()
	return app.world.CurrentTick()
}

// Dispatch 执行 dispatcher 中的所有阶段（基于 stages）。
func (app *Application) Dispatch() {
	app.dispatcher.Update()
}

// UpdateStage 执行指定阶段的所有系统
func (app *Application) UpdateStage(stageName string) {
	if stageName == StartupStageName {
		app.dispatcher.UpdateWithStageNameSerial(stageName)
		return
	}
	app.dispatcher.UpdateWithStageName(stageName)
}

// UpdateStageAndAdvanceTick 执行指定 stage，并可选择推进 tick
func (app *Application) UpdateStageAndAdvanceTick(stageName string, advanceTick bool) {
	if stageName == StartupStageName {
		app.dispatcher.UpdateWithStageNameAndTickSerial(stageName, advanceTick)
		return
	}
	app.dispatcher.UpdateWithStageNameAndTick(stageName, advanceTick)
}

// setRunner 设置自定义的应用运行器（包内使用）
func (app *Application) setRunner(runner AppRunner) {
	app.runnerMu.Lock()
	defer app.runnerMu.Unlock()
	app.runner = runner
}

// getRunner 获取当前的应用运行器（包内使用）
func (app *Application) getRunner() AppRunner {
	app.runnerMu.Lock()
	defer app.runnerMu.Unlock()
	return app.runner
}

// SpawnEntity 创建一个新实体。
func (app *Application) SpawnEntity() world.EntityID {
	return app.world.SpawnEntity()
}

// DespawnEntity 销毁一个实体。
func (app *Application) DespawnEntity(id world.EntityID) bool {
	return app.world.DespawnEntity(id)
}

// IsAlive 检查实体是否存活。
func (app *Application) IsAlive(id world.EntityID) bool {
	return app.world.IsAlive(id)
}

// EntityCount 返回存活实体数量。
func (app *Application) EntityCount() int {
	return app.world.EntityCount()
}

// Query 创建一个查询构建器。
func (app *Application) Query() *query.BuilderGeneric {
	return app.world.Query()
}

// QueryEntities 根据组件 ID 查询实体。
func (app *Application) QueryEntities(withIDs []component.ID, withoutIDs []component.ID) []world.EntityID {
	return app.world.QueryEntities(withIDs, withoutIDs)
}

// CreateEntityBuilder 创建一个实体生成器。
func (app *Application) CreateEntityBuilder() *store.EntityBuilder {
	return app.world.CreateEntityBuilder()
}

// BuildEntity 使用生成器构建实体。
func (app *Application) BuildEntity(builder *store.EntityBuilder, entityID world.EntityID) bool {
	return app.world.BuildEntity(builder, entityID)
}

// GetDispatcher 返回 dispatcher。
func (app *Application) GetDispatcher() *dispatcher.Dispatcher {
	return app.dispatcher
}

// GetSystemManager 返回 system manager。
func (app *Application) GetSystemManager() *dispatcher.SystemManager {
	return app.systemMgr
}

// GetComponentStore 返回组件存储。
func (app *Application) GetComponentStore() *store.Store {
	return app.world.ComponentStore()
}

// GetResourceStore 返回资源存储。
func (app *Application) GetResourceStore() *resource.Store {
	return app.world.ResourceStore()
}

// GetEventWriter returns the event writer for systems or external producers.
func (app *Application) GetEventWriter() *event.EventWriter {
	return app.eventWriter
}

// GetEventReader returns the event reader for consumers to poll.
func (app *Application) GetEventReader() *event.EventReader {
	return app.eventReader
}

// GetObserver 返回Observer管理器。
func (app *Application) GetObserver() *event.Observer {
	return app.observer
}

// EmitEvent 发送类型化事件（立即触发所有监听器）。
func EmitEvent[T any](app *Application, evt T) {
	event.Emit(app.observer, evt)
}

// StoreEvent 存储类型化事件（延迟处理）。
func StoreEvent[T any](app *Application, evt T) {
	event.Store(app.observer, evt)
}

// ProcessStoredEvents 处理所有存储的事件。
func (app *Application) ProcessStoredEvents() {
	app.observer.ProcessStored()
	// 同时处理命名事件
	app.observer.ProcessNamedEvents()
}

// Observe 注册一个系统监听指定事件类型
// trigger 是一个闭包，接收事件并执行系统
// 使用方式: app.Observe("AttackEvent", func(evt any) { /* 执行系统 */ })
func (app *Application) Observe(eventName string, trigger func(event any)) {
	if app == nil || eventName == "" || trigger == nil {
		return
	}

	app.observer.Observe(eventName, trigger)
}

// EmitNamedEvent 触发指定名称的事件，立即执行所有监听器
func (app *Application) EmitNamedEvent(eventName string, evt any) {
	if app == nil || eventName == "" {
		return
	}

	app.observer.EmitEvent(eventName, evt)
}

// StoreNamedEvent 存储一个指定名称的事件以延迟处理
func (app *Application) StoreNamedEvent(eventName string, evt any) {
	if app == nil || eventName == "" {
		return
	}

	app.observer.StoreNamedEvent(eventName, evt)
}

// ObserveEvent 注册一个系统监听指定事件类型（泛型版本，已弃用，使用 Observe 代替）
// 旧版本，保留用于向后兼容
func (app *Application) ObserveEvent(eventPrototype any, sys system.System) {
	if app == nil || sys == nil || eventPrototype == nil {
		return
	}

	eventType := reflect.TypeOf(eventPrototype)

	if eventType == nil {
		return
	}

	register := func(t reflect.Type) {
		if t == nil {
			return
		}
		event.AddListenerByType(app.observer, t, func(evt any) {
			app.runObservedSystem(sys, evt)
		}, nil)
	}

	register(eventType)
	if eventType.Kind() == reflect.Ptr {
		register(eventType.Elem())
	} else {
		register(reflect.PtrTo(eventType))
	}
}

func (app *Application) runObservedSystem(sys system.System, evt any) {
	if app == nil || sys == nil {
		return
	}

	commands := command.NewCommands(app.world.CurrentTick())
	queryCtx := system.NewQueryContext(app.world.ComponentStore())
	ctx := &system.Context{Commands: commands, Query: queryCtx, Events: app.eventWriter, Event: evt}

	sys.Run(ctx)
	app.executeCommands(commands)
}

func (app *Application) executeCommands(commands *command.Commands) {
	if app == nil || commands == nil {
		return
	}

	executor := &observerCommandExecutor{
		world: app.world,
		tick:  app.world.CurrentTick(),
	}

	for _, cmd := range commands.GetCommands() {
		cmd.Execute(executor)
	}
}

type observerCommandExecutor struct {
	world *world.World
	tick  world.Tick
}

func (ce *observerCommandExecutor) SpawnEntity(entityID world.EntityID, componentIDs []component.ID, components map[component.ID]interface{}) world.EntityID {
	return ce.world.SpawnEntityWithID(entityID, componentIDs, components)
}

func (ce *observerCommandExecutor) DespawnEntity(entityID world.EntityID) {
	ce.world.DespawnEntity(entityID)
}

func (ce *observerCommandExecutor) AddComponent(entityID world.EntityID, componentID component.ID, comp interface{}) bool {
	arcStorage := ce.world.GetArchetypeStorage()
	storage := arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	arch := storage.GetArchetype()
	if arch.Contains(componentID) {
		return storage.SetComponent(entityID, componentID, comp)
	}

	components := make(map[component.ID]interface{}, len(arch.ComponentIDs)+1)
	componentIDsOut := make([]component.ID, 0, len(arch.ComponentIDs)+1)

	for _, id := range arch.ComponentIDs {
		componentIDsOut = append(componentIDsOut, id)
		components[id] = storage.GetComponent(entityID, id)
	}

	componentIDsOut = append(componentIDsOut, componentID)
	components[componentID] = comp

	arcStorage.RemoveEntity(entityID, ce.tick)
	arcStorage.AddEntity(entityID, ce.tick, componentIDsOut, components)
	return true
}

func (ce *observerCommandExecutor) RemoveComponent(entityID world.EntityID, componentID component.ID) bool {
	arcStorage := ce.world.GetArchetypeStorage()
	storage := arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	arch := storage.GetArchetype()
	if !arch.Contains(componentID) {
		return false
	}

	components := make(map[component.ID]interface{}, len(arch.ComponentIDs)-1)
	componentIDsOut := make([]component.ID, 0, len(arch.ComponentIDs)-1)

	for _, id := range arch.ComponentIDs {
		if id == componentID {
			continue
		}
		componentIDsOut = append(componentIDsOut, id)
		components[id] = storage.GetComponent(entityID, id)
	}

	arcStorage.RemoveEntity(entityID, ce.tick)
	arcStorage.AddEntity(entityID, ce.tick, componentIDsOut, components)
	return true
}

func (ce *observerCommandExecutor) SetComponent(entityID world.EntityID, componentID component.ID, comp interface{}) bool {
	arcStorage := ce.world.GetArchetypeStorage()
	storage := arcStorage.GetStorage(entityID)
	if storage == nil {
		return false
	}

	return storage.SetComponent(entityID, componentID, comp)
}

// Exit 触发应用退出
func (app *Application) Exit() {
	app.exitOnce.Do(func() {
		close(app.exitChan)
	})
}

// GetAppExitChannel 返回应用退出通道（用于 select 阻塞式等待）
func (app *Application) GetAppExitChannel() <-chan struct{} {
	return app.exitChan
}

// SetWindowConfig 设置窗口配置
func (app *Application) SetWindowConfig(cfg WindowConfig) {
	app.windowCfgMu.Lock()
	defer app.windowCfgMu.Unlock()
	app.windowConfig = cfg
}

// GetWindowConfig 获取窗口配置
func (app *Application) GetWindowConfig() (WindowConfig, bool) {
	app.windowCfgMu.Lock()
	defer app.windowCfgMu.Unlock()
	return app.windowConfig, true
}

// GetTime 返回全局时间资源
// 如果使用了 TimePlugin（包含在 DefaultPlugins 中），则从资源系统获取
// 如果没有使用 TimePlugin，返回 nil
func (app *Application) GetTime() *Time {
	// 优先从内部缓存获取（向后兼容）
	if app.time != nil {
		return app.time
	}
	
	// 从资源系统获取（插件模式）
	time, exists := GetResource[Time](app)
	if exists {
		// 缓存到内部字段以提高性能
		app.time = &time
		return app.time
	}
	
	return nil
}

// EnableDebugLog 启用调试日志
func (app *Application) EnableDebugLog(level log.Level) {
	if !app.debugEnabled {
		app.debugEnabled = true
		// 添加 stdout 处理器
		log.AddHandler(log.NewStdoutHandler())
		// 设置日志级别
		log.SetMinLevel(level)
		// 订阅 ECS 框架核心包
		log.Subscribe("ecs.app")
		log.Subscribe("ecs.builder")
		log.Subscribe("ecs.dispatcher")
		log.Subscribe("ecs.commands")
		log.Subscribe("ecs.event")
		log.Info("ecs.app", "Debug logging enabled", "level", level.String())
	}
}

// DisableDebugLog 禁用调试日志
func (app *Application) DisableDebugLog() {
	if app.debugEnabled {
		app.debugEnabled = false
		log.Info("ecs.app", "Debug logging disabled")
		// 注意：这里不清除 handler，因为可能有用户自定义的 handler
	}
}

// IsDebugEnabled 返回是否启用了调试日志
func (app *Application) IsDebugEnabled() bool {
	return app.debugEnabled
}
