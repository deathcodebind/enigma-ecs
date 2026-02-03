# Query and Resource System

这个项目为 ECS 框架添加了查询和资源系统。

## 新功能

### 1. Query System（查询系统）

查询系统提供了便捷的方式来筛选具有特定组件的实体。

#### 使用示例

```go
import (
    "enigma-ecs/pkg/ecs/query"
    "enigma-ecs/pkg/ecs/store"
)

// 注册组件
store.Register[Position]()
store.Register[Velocity]()
store.Register[Player]()

// 创建查询：查找所有具有 Position 和 Velocity 但不具有 Player 的实体
posID := store.GetID[Position]()
velID := store.GetID[Velocity]()
playerID := store.GetID[Player]()

// 使用 Builder 构建查询
q := query.NewBuilderGeneric(store).
    WithComponent(posID).
    WithComponent(velID).
    WithoutComponent(playerID).
    Build()

// 执行查询
entities := q.Execute()
for _, entity := range entities {
    // 处理每个实体
}
```

#### Filter API

```go
// 创建 Filter
filter := query.NewFilterGeneric().
    WithComponent(posID).
    WithoutComponent(playerID)

// 使用 Filter 创建查询
q := query.NewQuery(store, filter.ToFilter())
entities := q.Execute()
```

### 2. Tag Components（标记组件）

标记组件是没有数据的组件，仅用于标记实体的类型或状态。

#### 使用示例

```go
// 定义标记组件
type Player struct{}
type Enemy struct{}
type Dead struct{}

// 注册为标记组件
store.RegisterTag[Player]()
store.RegisterTag[Enemy]()
store.RegisterTag[Dead]()

// 创建实体并添加标记
builder := store.NewEntityBuilder(s)
builder.AddTag[Player]()  // 标记为玩家
builder.Build(entityID, tick)

// 查询带有标记的实体
playerID := store.GetID[Player]()
query := query.NewBuilderGeneric(store).
    WithComponent(playerID).
    Build()
players := query.Execute()
```

**优化**：标记组件不占用独立的存储列，节省内存。

### 3. Resource System（资源系统）

资源系统提供全局单例资源的存储和访问。

#### 使用示例

```go
import (
    "enigma-ecs/pkg/ecs/resource"
    "enigma-ecs/pkg/ecs/world"
)

// 定义资源类型
type GameConfig struct {
    Title string
    FPS   int
}

type Score struct {
    Value int
}

// 创建资源注册表和存储
reg := resource.NewRegistry(resource.NewTypeRegistry())
resource.SetGlobalRegistry(reg)

// 注册资源类型
resource.GlobalRegister[GameConfig]()
resource.GlobalRegister[Score]()

// 创建资源存储
store := resource.NewStore(reg)

// 设置资源
resource.Set(store, GameConfig{
    Title: "My Game",
    FPS:   60,
}, world.Tick(1))

resource.Set(store, Score{Value: 100}, world.Tick(2))

// 获取资源
config, ok := resource.Get[GameConfig](store)
if ok {
    fmt.Printf("Game: %s, FPS: %d\n", config.Title, config.FPS)
}

// 检查资源是否存在
if resource.Has[Score](store) {
    score, _ := resource.Get[Score](store)
    fmt.Printf("Score: %d\n", score.Value)
}

// 移除资源
resource.Remove[GameConfig](store, world.Tick(3))

// 获取最后修改的 tick
changeTick := store.GetChangeTick()
```

#### 资源特性

- **线程安全**：使用 lock-free CAS 操作实现并发安全
- **变更追踪**：记录最后修改的 tick
- **类型安全**：通过泛型提供类型安全的 API

## API 总结

### Query Package

- `query.NewFilter()` - 创建过滤器
- `query.NewFilterGeneric()` - 创建泛型过滤器包装
- `query.NewBuilder(store)` - 创建查询构建器
- `query.NewBuilderGeneric(store)` - 创建泛型查询构建器
- `query.NewQuery(store, filter)` - 从过滤器创建查询
- `Filter.With(id)` - 添加必需组件 ID
- `Filter.Without(id)` - 添加排除组件 ID
- `Builder.Build()` - 构建查询
- `Query.Execute()` - 执行查询返回实体列表

### Store Package（新增）

- `store.RegisterTag[T]()` - 注册标记组件
- `store.IsTagID(id)` - 检查是否为标记组件
- `store.EntitiesWithFilter(withIDs, withoutIDs)` - 根据过滤器查询实体

### Resource Package

- `resource.NewRegistry(typeRegistry)` - 创建资源注册表
- `resource.NewStore(registry)` - 创建资源存储
- `resource.SetGlobalRegistry(reg)` - 设置全局注册表
- `resource.GlobalRegister[T]()` - 全局注册资源类型
- `resource.GlobalGetID[T]()` - 获取资源类型 ID
- `resource.Set[T](store, value, tick)` - 设置资源
- `resource.Get[T](store)` - 获取资源
- `resource.Has[T](store)` - 检查资源是否存在
- `resource.Remove[T](store, tick)` - 移除资源
- `Store.GetChangeTick()` - 获取最后修改的 tick

## 架构设计

### Query System

- **Builder Pattern**：流式 API 构建复杂查询
- **Filter Pattern**：分离查询条件和查询执行
- **泛型支持**：通过辅助函数提供类型安全

### Tag Components

- **特化存储**：在 Archetype 层识别标记组件，不分配存储列
- **标记追踪**：TypeRegistry 和 ComponentRegistry 维护标记组件 ID 集合
- **零开销访问**：Get/Set 操作直接返回空结构体

### Resource System

- **并行类型系统**：独立于组件的类型注册表
- **Lock-Free 存储**：使用 atomic.Pointer 和 CAS 循环实现无锁并发
- **变更追踪**：atomic tick 计数器记录修改时间

## 测试覆盖

- ✅ Query filtering（查询过滤）
- ✅ Query builder（查询构建器）
- ✅ Query execution（查询执行）
- ✅ Query with exclusion（排除查询）
- ✅ Resource registration（资源注册）
- ✅ Resource CRUD operations（资源增删改查）
- ✅ Resource concurrency（资源并发）
- ✅ Store filtering（存储过滤）
- ✅ Tag component integration（标记组件集成）

## 运行测试

```bash
# 运行所有测试
go test ./pkg/ecs/... -v

# 运行查询测试
go test ./pkg/ecs/query -v

# 运行资源测试
go test ./pkg/ecs/resource -v

# 运行存储测试（包含标记组件测试）
go test ./pkg/ecs/store -v
```

所有测试都已通过！✅
