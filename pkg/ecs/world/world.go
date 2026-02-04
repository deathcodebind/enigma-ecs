package world

import (
	"enigma-ecs/pkg/ecs/archetype"
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/query"
	"enigma-ecs/pkg/ecs/resource"
	"enigma-ecs/pkg/ecs/store"
	"sync/atomic"
)

// World 是 ECS 系统的核心，集成了所有数据管理功能。
type World struct {
	// 当前 tick
	currentTick atomic.Uint64

	// 组件系统
	componentRegistry *store.ComponentRegistry
	archetypeStorage  *archetype.ArchetypeStorage
	componentStore    *store.Store

	// 资源系统
	resourceRegistry *resource.Registry
	resourceStore    *resource.Store

	// 实体管理
	entities *SparseSet

	// 查询缓存（可选）
	queryCache map[string]*query.Query
}

// NewWorld 创建一个新的 World 实例。
func NewWorld() *World {
	// 初始化组件系统（使用全局注册表，避免多 World 重置导致 ID 失效）
	componentRegistry := store.GetGlobalRegistry()
	if componentRegistry == nil {
		componentReg := component.NewTypeRegistry()
		componentRegistry = store.NewComponentRegistry(componentReg)
		store.SetGlobalRegistry(componentRegistry)
	}
	arcStorage := archetype.NewArchetypeStorage(componentRegistry.GetTypeRegistry())
	componentStore := store.NewStore(arcStorage, componentRegistry)

	// 初始化资源系统（使用全局注册表，避免多 World 重置导致 ID 失效）
	resourceRegistry := resource.GetGlobalRegistry()
	if resourceRegistry == nil {
		resourceReg := resource.NewTypeRegistry()
		resourceRegistry = resource.NewRegistry(resourceReg)
		resource.SetGlobalRegistry(resourceRegistry)
	}
	resourceStore := resource.NewStore(resourceRegistry)

	return &World{
		currentTick:       atomic.Uint64{},
		componentRegistry: componentRegistry,
		archetypeStorage:  arcStorage,
		componentStore:    componentStore,
		resourceRegistry:  resourceRegistry,
		resourceStore:     resourceStore,
		entities:          NewSparseSet(),
		queryCache:        make(map[string]*query.Query),
	}
}

// NewWorldFromStore creates a World using an existing component store.
// This is useful for integrating legacy store-based systems.
func NewWorldFromStore(s *store.Store) *World {
	if s == nil {
		return NewWorld()
	}

	// Initialize resource system (do not override global registry)
	resourceRegistry := resource.GetGlobalRegistry()
	if resourceRegistry == nil {
		resourceReg := resource.NewTypeRegistry()
		resourceRegistry = resource.NewRegistry(resourceReg)
		resource.SetGlobalRegistry(resourceRegistry)
	}
	resourceStore := resource.NewStore(resourceRegistry)

	return &World{
		currentTick:       atomic.Uint64{},
		componentRegistry: s.GetRegistry(),
		archetypeStorage:  s.GetArchetypeStorage(),
		componentStore:    s,
		resourceRegistry:  resourceRegistry,
		resourceStore:     resourceStore,
		entities:          NewSparseSet(),
		queryCache:        make(map[string]*query.Query),
	}
}

// CurrentTick 返回当前 tick。
func (w *World) CurrentTick() Tick {
	return Tick(w.currentTick.Load())
}

// NextTick 推进到下一个 tick。
func (w *World) NextTick() Tick {
	next := w.currentTick.Add(1)
	return Tick(next)
}

// SetTick 设置当前 tick（通常不建议直接使用）。
func (w *World) SetTick(tick Tick) {
	w.currentTick.Store(uint64(tick))
}

// ============ 组件操作 ============

// ComponentStore 返回底层的 component store。
func (w *World) ComponentStore() *store.Store {
	return w.componentStore
}

// ============ 资源操作 ============

// ResourceStore 返回底层的 resource store。
func (w *World) ResourceStore() *resource.Store {
	return w.resourceStore
}

// ============ 实体操作 ============

// SpawnEntity 创建一个新实体。
func (w *World) SpawnEntity() EntityID {
	// 从 sparse set 获取下一个可用的 index
	id := EntityID{
		Index:      uint32(w.entities.Len()),
		Generation: 1,
	}
	// 创建空组件集实体
	_ = w.archetypeStorage.AddEntity(id, w.CurrentTick(), []component.ID{}, map[component.ID]interface{}{})
	w.entities.Add(id, w.CurrentTick())
	return id
}

// SpawnEntityWithID 使用指定 ID 创建实体（供命令执行器使用）。
// 注意：调用方需确保 ID 不与现有实体冲突。
func (w *World) SpawnEntityWithID(id EntityID, componentIDs []component.ID, components map[component.ID]interface{}) EntityID {
	_ = w.archetypeStorage.AddEntity(id, w.CurrentTick(), componentIDs, components)
	w.entities.Add(id, w.CurrentTick())
	return id
}

// DespawnEntity 销毁一个实体。
func (w *World) DespawnEntity(id EntityID) bool {
	if !w.entities.Contains(id) {
		return false
	}
	w.entities.Remove(id, w.CurrentTick())
	w.componentStore.RemoveEntity(id, w.CurrentTick())
	return true
}

// IsAlive 检查实体是否存活。
func (w *World) IsAlive(id EntityID) bool {
	return w.entities.Contains(id)
}

// EntityCount 返回存活实体的数量。
func (w *World) EntityCount() int {
	return w.entities.Len()
}

// ============ 查询操作 ============

// Query 创建一个新查询。
func (w *World) Query() *query.BuilderGeneric {
	return query.NewBuilderGeneric(w.componentStore)
}

// QueryEntities 根据组件 ID 查询实体。
func (w *World) QueryEntities(withIDs []component.ID, withoutIDs []component.ID) []EntityID {
	return w.componentStore.EntitiesWithFilter(withIDs, withoutIDs)
}

// ============ 实体生成器 ============

// CreateEntityBuilder 创建一个实体构建器。
func (w *World) CreateEntityBuilder() *store.EntityBuilder {
	return store.NewEntityBuilder(w.componentStore)
}

// BuildEntity 使用生成器构建实体。
func (w *World) BuildEntity(builder *store.EntityBuilder, entityID EntityID) bool {
	if !builder.Build(entityID, w.CurrentTick()) {
		return false
	}
	w.entities.Add(entityID, w.CurrentTick())
	return true
}

// ============ 获取内部系统 ============

// GetArchetypeStorage 返回原型存储。
func (w *World) GetArchetypeStorage() *archetype.ArchetypeStorage {
	return w.archetypeStorage
}

// GetComponentRegistry 返回组件注册表。
func (w *World) GetComponentRegistry() *store.ComponentRegistry {
	return w.componentRegistry
}

// GetResourceRegistry 返回资源注册表。
func (w *World) GetResourceRegistry() *resource.Registry {
	return resource.GetGlobalRegistry()
}

// GetEntities 返回实体 sparse set。
func (w *World) GetEntities() *SparseSet {
	return w.entities
}
