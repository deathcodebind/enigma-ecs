package ecs

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/dispatcher"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/query"
	"enigma-ecs/pkg/ecs/resource"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"strconv"
	"sync"
)

// Application 是整个 ECS 系统的主要入口点，集成了所有功能。
type Application struct {
	world        *world.World
	dispatcher   *dispatcher.Dispatcher
	systemMgr    *dispatcher.SystemManager
	sysSeq       int
	eventBus     *event.EventBus
	observer     *event.Observer
	exitChan     chan struct{}
	exitOnce     sync.Once
	debugEnabled bool // 是否启用调试日志
}

// NewApplication 创建一个新的应用实例。
func NewApplication() *Application {
	w := world.NewWorld()
	d := dispatcher.NewDispatcher(w)
	sm := dispatcher.NewSystemManager(w)
	eb := event.NewEventBus()
	obs := event.NewObserver()

	return &Application{
		world:        w,
		dispatcher:   d,
		systemMgr:    sm,
		eventBus:     eb,
		observer:     obs,
		exitChan:     make(chan struct{}),
		debugEnabled: false, // 默认不启用调试日志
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

// GetEventBus 返回事件总线。
func (app *Application) GetEventBus() *event.EventBus {
	return app.eventBus
}

// CreateSubscriberContext 为系统创建事件订阅上下文。
func (app *Application) CreateSubscriberContext() *event.SubscriberContext {
	return event.NewSubscriberContext(app.eventBus)
}

// PublishEvent 发送事件到指定类型的所有订阅者。
func (app *Application) PublishEvent(eventType string, event any) {
	app.eventBus.Publish(eventType, event)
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
