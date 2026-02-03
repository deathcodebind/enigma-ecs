# Enigma ECS - Generic Component API

## 概述

Enigma ECS 提供了一个类型安全的泛型 API，用于管理组件和实体，完全避免了直接暴露 `reflect.Type`。

## 核心概念

### 1. 组件注册 (Component Registration)

```go
// 注册组件类型
Register[Position]()
Register[Velocity]()
Register[Health]()

// 获取组件 ID（可选，通常不需要）
id := GetID[Position]()
```

### 2. 存储初始化 (Store Initialization)

```go
// 创建组件注册表和存储
componentReg := component.NewTypeRegistry()
arcStorage := archetype.NewArchetypeStorage(componentReg)
registry := store.NewComponentRegistry(componentReg)
store := store.NewStore(arcStorage, registry)
```

## 使用示例

### 创建带组件的实体

#### 方式1：使用 Builder 模式（推荐）

```go
entityID := world.EntityID{Index: 1, Generation: 1}

builder := store.NewEntityBuilder(store)
store.Add(builder, Position{X: 10, Y: 20})
store.Add(builder, Velocity{DX: 1, DY: 2})
store.Add(builder, Health{HP: 100, MaxHP: 100})

builder.Build(entityID, world.Tick(1))
```

### 获取组件

```go
// 获取单个组件
pos, ok := store.GetComponent[Position](store, entityID)
if ok {
    fmt.Printf("Position: X=%f, Y=%f\n", pos.X, pos.Y)
}

// 检查组件是否存在
if store.HasComponent[Velocity](store, entityID) {
    fmt.Println("Entity has Velocity component")
}
```

### 修改组件

```go
// 单个更新
store.SetComponent(store, entityID, Position{X: 30, Y: 40})

// 链式更新
modifier := store.NewComponentModifier(store, entityID)
store.Set(modifier, Position{X: 50, Y: 60})
store.Set(modifier, Velocity{DX: 2, DY: 3})

if !modifier.IsFailed() {
    fmt.Println("All updates succeeded")
}
```

### 查询实体

```go
// 创建查询
query := store.NewQuery(store)
store.With[Position](query)
store.With[Velocity](query)

// 执行查询，获取所有同时拥有 Position 和 Velocity 的实体
entities := query.Execute()

for _, entityID := range entities {
    pos, _ := store.GetComponent[Position](store, entityID)
    vel, _ := store.GetComponent[Velocity](store, entityID)
    // 处理实体
}
```

### 删除实体

```go
store.RemoveEntity(store, entityID, world.Tick(2))
```

## API 参考

### 全局函数

#### `Register[T any]() component.ID`
注册一个组件类型，返回其 ID。如果已注册则返回已有 ID。

#### `GetID[T any]() component.ID`
获取已注册组件类型的 ID，如果未注册则返回 0。

#### `GetComponent[T any](s *Store, entityID world.EntityID) (T, bool)`
获取实体的组件，返回组件值和是否找到。

#### `SetComponent[T any](s *Store, entityID world.EntityID, component T) bool`
更新实体的组件，返回是否成功。

#### `HasComponent[T any](s *Store, entityID world.EntityID) bool`
检查实体是否有特定组件。

### Store 类型

#### `NewStore(arcStorage *ArchetypeStorage, registry *ComponentRegistry) *Store`
创建新的存储。

#### `(s *Store) AddEntity(entityID world.EntityID, tick world.Tick, components ...interface{}) bool`
添加实体（使用可变参数）。

#### `(s *Store) RemoveEntity(entityID world.EntityID, tick world.Tick) bool`
删除实体。

#### `(s *Store) EntityExists(entityID world.EntityID) bool`
检查实体是否存在。

### EntityBuilder 类型

#### `NewEntityBuilder(store *Store) *EntityBuilder`
创建新的实体构建器。

#### `Add[T any](eb *EntityBuilder, component T) *EntityBuilder`
添加组件到构建器（链式调用）。

#### `(eb *EntityBuilder) Build(entityID world.EntityID, tick world.Tick) bool`
构建实体。

### ComponentModifier 类型

#### `NewComponentModifier(store *Store, entityID world.EntityID) *ComponentModifier`
创建组件修改器。

#### `Set[T any](cm *ComponentModifier, component T) *ComponentModifier`
设置组件（链式调用）。

#### `Get[T any](cm *ComponentModifier) (T, bool)`
获取组件。

#### `(cm *ComponentModifier) IsFailed() bool`
检查是否有操作失败。

### Query 类型

#### `NewQuery(store *Store) *Query`
创建新查询。

#### `With[T any](q *Query) *Query`
添加组件类型到查询（链式调用）。

#### `(q *Query) Execute() []world.EntityID`
执行查询，返回匹配的实体 ID 列表。

## 架构特点

### 无锁设计
- 所有读操作都是无锁的
- 写操作使用原子 CAS（Compare-And-Swap）
- Tick 版本追踪所有修改

### 类型安全
- 完全利用 Go 泛型系统
- 编译时类型检查
- 无 `reflect.Type` 暴露

### 高性能
- Dense 数组存储（cache-friendly）
- Sparse Set 实现 O(1) 查询
- 最小化内存碎片

## 完整示例

```go
package main

import (
    "enigma-ecs/pkg/ecs/archetype"
    "enigma-ecs/pkg/ecs/component"
    "enigma-ecs/pkg/ecs/store"
    "enigma-ecs/pkg/ecs/world"
)

type Position struct{ X, Y float32 }
type Velocity struct{ DX, DY float32 }

func main() {
    // 初始化
    componentReg := component.NewTypeRegistry()
    arcStorage := archetype.NewArchetypeStorage(componentReg)
    registry := store.NewComponentRegistry(componentReg)
    s := store.NewStore(arcStorage, registry)

    // 注册组件
    store.Register[Position]()
    store.Register[Velocity]()

    // 创建实体
    e1 := world.EntityID{Index: 1, Generation: 1}
    builder := store.NewEntityBuilder(s)
    store.Add(builder, Position{X: 10, Y: 20})
    store.Add(builder, Velocity{DX: 1, DY: 2})
    builder.Build(e1, world.Tick(1))

    // 查询
    q := store.NewQuery(s)
    store.With[Position](q)
    store.With[Velocity](q)
    entities := q.Execute()

    // 修改
    for _, id := range entities {
        pos, _ := store.GetComponent[Position](s, id)
        store.SetComponent(s, id, Position{X: pos.X + 1, Y: pos.Y + 1})
    }
}
```
