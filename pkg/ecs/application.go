//go:build ignore
// +build ignore

package ecs

// NewApplication 创建一个新的应用实例。
func NewApplication() *Application {
    w := world.NewWorld()
    d := dispatcher.NewDispatcher(w)
    sm := dispatcher.NewSystemManager(w)

    return &Application{
        world:      w,
        dispatcher: d,
        systemMgr:  sm,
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
    app.systemMgr.AddSystem(sys)
}

// AddSystemStage 添加一个系统阶段到 dispatcher。
func (app *Application) AddSystemStage(stage *dispatcher.SystemStage) {
    app.dispatcher.AddStage(stage)
}

// Update 执行一个更新周期（使用 SystemManager）。
func (app *Application) Update() world.Tick {
    return app.systemMgr.ExecuteSystemsAndCommit(app.world.CurrentTick())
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

































































































































































































}	return app.world.ResourceStore()func (app *Application) GetResourceStore() *resource.Store {// GetResourceStore 返回资源存储。}	return app.world.ComponentStore()func (app *Application) GetComponentStore() *store.Store {// GetComponentStore 返回组件存储。}	return app.systemMgrfunc (app *Application) GetSystemManager() *dispatcher.SystemManager {// GetSystemManager 返回 system manager。}	return app.dispatcherfunc (app *Application) GetDispatcher() *dispatcher.Dispatcher {// GetDispatcher 返回 dispatcher。// ============ 底层访问 ============}	return app.world.BuildEntity(builder, entityID)func (app *Application) BuildEntity(builder *store.EntityBuilder, entityID world.EntityID) bool {// BuildEntity 使用生成器构建实体。}	return app.world.CreateEntityBuilder()func (app *Application) CreateEntityBuilder() *store.EntityBuilder {// CreateEntityBuilder 创建一个实体生成器。// ============ 实体生成器 ============}	return app.world.QueryEntities(withIDs, withoutIDs)func (app *Application) QueryEntities(withIDs []component.ID, withoutIDs []component.ID) []world.EntityID {// QueryEntities 根据组件 ID 查询实体。}	return app.world.Query()func (app *Application) Query() *query.BuilderGeneric {// Query 创建一个查询构建器。// ============ 查询操作 ============}	return app.world.RemoveResource[T]()func (app *Application) RemoveResource[T any]() bool {// RemoveResource 移除资源。}	return app.world.HasResource[T]()func (app *Application) HasResource[T any]() bool {// HasResource 检查资源是否存在。}	return app.world.GetResource[T]()func (app *Application) GetResource[T any]() (T, bool) {// GetResource 获取资源值。}	return app.world.SetResource(value)func (app *Application) SetResource[T any](value T) bool {// SetResource 设置资源值。}	return app.world.RegisterResource[T]()func (app *Application) RegisterResource[T any]() resource.ID {// RegisterResource 注册一个资源类型。// ============ 资源操作 ============}	return app.world.RemoveComponent[T](entityID)func (app *Application) RemoveComponent[T any](entityID world.EntityID) bool {// RemoveComponent 从实体移除一个组件。}	return app.world.HasComponent[T](entityID)func (app *Application) HasComponent[T any](entityID world.EntityID) bool {// HasComponent 检查实体是否有某个组件。}	return app.world.GetComponent[T](entityID)func (app *Application) GetComponent[T any](entityID world.EntityID) (T, bool) {// GetComponent 从实体获取一个组件。}	return app.world.AddComponent(entityID, value)func (app *Application) AddComponent[T any](entityID world.EntityID, value T) bool {// AddComponent 给实体添加一个组件。}	return app.world.RegisterTag[T]()func (app *Application) RegisterTag[T any]() component.ID {// RegisterTag 注册一个标记组件类型。}	return app.world.RegisterComponent[T]()func (app *Application) RegisterComponent[T any]() component.ID {// RegisterComponent 注册一个组件类型。// ============ 组件操作 ============}	return app.world.EntityCount()func (app *Application) EntityCount() int {// EntityCount 返回存活实体数量。}	return app.world.IsAlive(id)func (app *Application) IsAlive(id world.EntityID) bool {// IsAlive 检查实体是否存活。}	return app.world.DespawnEntity(id)func (app *Application) DespawnEntity(id world.EntityID) bool {// DespawnEntity 销毁一个实体。}	return app.world.SpawnEntity()func (app *Application) SpawnEntity() world.EntityID {// SpawnEntity 创建一个新实体。// ============ 实体操作 ============}	app.dispatcher.Update()func (app *Application) Dispatch() {// Dispatch 执行 dispatcher 中的所有阶段（基于 stages）。}	return app.systemMgr.ExecuteSystemsAndCommit(app.world.CurrentTick())func (app *Application) Update() world.Tick {// Update 执行一个更新周期（使用 SystemManager）。// ============ 执行 ============}	app.dispatcher.AddStage(stage)func (app *Application) AddSystemStage(stage *dispatcher.SystemStage) {// AddSystemStage 添加一个系统阶段到 dispatcher。}	app.systemMgr.AddSystem(sys)func (app *Application) AddSystem(sys system.System) {// AddSystem 添加一个系统。// ============ 系统管理 ============}	return app.world.CurrentTick()func (app *Application) GetCurrentTick() world.Tick {// GetCurrentTick 返回当前 tick。}	return app.worldfunc (app *Application) GetWorld() *world.World {// GetWorld 返回关联的 World。// ============ World 访问 ============}	}		systemMgr:  sm,		dispatcher: d,		world:      w,	return &Application{	sm := dispatcher.NewSystemManager(w)	d := dispatcher.NewDispatcher(w)	w := world.NewWorld()func NewApplication() *Application {// NewApplication 创建一个新的应用实例。}	systemMgr  *dispatcher.SystemManager	dispatcher *dispatcher.Dispatcher	world      *world.Worldtype Application struct {// Application 是整个 ECS 系统的主要入口点，集成了所有功能。)	"enigma-ecs/pkg/ecs/world"	"enigma-ecs/pkg/ecs/system"	"enigma-ecs/pkg/ecs/store"	"enigma-ecs/pkg/ecs/resource"	"enigma-ecs/pkg/ecs/query"	"enigma-ecs/pkg/ecs/dispatcher"	"enigma-ecs/pkg/ecs/component"import (