# Observer 事件系统总结

## 项目状态

✅ **所有测试通过** - 138个测试，8个包，全部PASS

### 测试结果
- `enigma-ecs/pkg/ecs`: ✅ PASS
- `enigma-ecs/pkg/ecs/archetype`: ✅ PASS  
- `enigma-ecs/pkg/ecs/dispatcher`: ✅ PASS
- `enigma-ecs/pkg/ecs/event`: ✅ PASS (14 tests)
- `enigma-ecs/pkg/ecs/query`: ✅ PASS
- `enigma-ecs/pkg/ecs/resource`: ✅ PASS
- `enigma-ecs/pkg/ecs/store`: ✅ PASS
- `enigma-ecs/pkg/ecs/world`: ✅ PASS

## 核心设计

### 1. Event 接口 (`pkg/ecs/event/event_base.go`)

```go
type Event interface {
    GetSource() EntityID
    GetTarget() EntityID
    SetSource(EntityID)
    SetTarget(EntityID)
}
```

**特点:**
- 所有事件必须有 Source 和 Target 这两个 EntityID 字段
- Source: 事件的发起者
- Target: 事件的目标对象
- 广播事件: Target 为空 EntityID

### 2. BaseEvent 结构

```go
type BaseEvent struct {
    Source EntityID
    Target EntityID
}

// 便捷构造函数
func NewBaseEventWithIDs(source, target EntityID) BaseEvent
```

**便捷方法:**
- `HasSource()`: 检查是否有源实体
- `HasTarget()`: 检查是否有目标实体
- `IsBroadcast()`: 检查是否为广播事件（无目标）

**使用方式:**
```go
type PlayerDamageEvent struct {
    event.BaseEvent
    DamageAmount int
    DamageType   string
}

// 创建事件
evt := &PlayerDamageEvent{
    BaseEvent: event.NewBaseEventWithIDs(attacker, victim),
    DamageAmount: 25,
    DamageType: "slash",
}
```

### 3. Observer 过滤系统 (`pkg/ecs/event/observer.go`)

Observer 支持多种过滤模式：

#### 基础过滤
```go
// 添加基础监听器（无过滤）
event.AddListener(obs, func(evt *MyEvent) { })

// 来自特定实体的事件
event.AddListenerForSource(obs, handler, sourceEntity)

// 针对特定实体的事件
event.AddListenerForTarget(obs, handler, targetEntity)

// 来自特定source且针对特定target的事件
event.AddListenerForSourceAndTarget(obs, handler, source, target)
```

#### 自定义过滤
```go
type EventFilter func(Event) bool

event.AddListenerWithFilter(obs, handler, func(evt Event) bool {
    if dmg, ok := evt.(*DamageEvent); ok {
        return dmg.Damage > 10 // 只处理伤害>10的事件
    }
    return false
})
```

### 4. Application 层 API (`pkg/ecs/observer.go`)

提供了高层次的fluent API：

```go
// 基础监听
Observe(app, func(evt *PlayerDamageEvent) {
    // 处理所有伤害事件
})

// 监听特定来源
ObserveSource(app, func(evt *PlayerDamageEvent) {
    // 只处理来自指定实体的事件
}, playerEntity)

// 监听特定目标
ObserveTarget(app, func(evt *PlayerDamageEvent) {
    // 只处理针对指定实体的事件
}, playerEntity)

// 监听特定source和target
ObserveSourceAndTarget(app, func(evt *PlayerDamageEvent) {
    // 只处理特定实体对之间的事件
}, attacker, victim)

// 自定义过滤
ObserveWithFilter(app, func(evt *PlayerDamageEvent) {
    // 自定义逻辑
}, func(evt event.Event) bool {
    if dmg, ok := evt.(*PlayerDamageEvent); ok {
        return dmg.DamageAmount > 50
    }
    return false
})

// 事件发送
EmitEvent(app, evt)  // 立即触发监听器

// 延迟处理
StoreEvent(app, evt)
app.ProcessStoredEvents()
```

## 关键改进

### 原始设计问题
- ❌ 事件使用 int 关联实体（违反ECS原则）
- ❌ 没有内置的source/target支持
- ❌ 过滤逻辑散在各处

### 新设计解决方案
- ✅ 使用 EntityID 关联实体
- ✅ Event接口强制支持source和target
- ✅ 集中式过滤逻辑（EventFilter）
- ✅ 多种过滤模式满足不同场景
- ✅ 遵循ECS系统使用习惯

## 应用层集成测试

创建了8个全面的应用层测试 (`pkg/ecs/observer_app_test.go`)：

1. **TestApplicationObserveBasic** ✅
   - 基础监听功能

2. **TestApplicationObserveSource** ✅
   - 来源实体过滤
   
3. **TestApplicationObserveTarget** ✅
   - 目标实体过滤
   - 包括广播事件处理

4. **TestApplicationObserveSourceAndTarget** ✅
   - 双重实体过滤
   - 验证source和target都要匹配

5. **TestApplicationStoreEventWithFilter** ✅
   - 延迟事件处理
   - 延迟事件也支持过滤

6. **TestApplicationMultipleListenersPerEvent** ✅
   - 多个监听器
   - 不同过滤条件的监听器共存

7. **TestApplicationComplexScenario** ✅
   - 复杂场景测试
   - 多个实体、多种事件、多个监听器

8. **TestApplicationObserveWithCustomFilter** ✅
   - 自定义过滤条件
   - 基于事件属性的过滤

## 技术细节

### 泛型约束

使用 `T any` 而不是 `T Event` 的原因：

Go的接口和泛型的限制：
- Event接口的SetSource/SetTarget需要指针接收者（可以修改）
- GetSource/GetTarget需要值接收者（只读）
- Go不允许在同一接口混合指针和值接收者
- 解决方案：使用 `T any` + 运行时类型检查

```go
func Emit[T any](obs *Observer, event T) {
    // 运行时类型检查，支持实现Event接口的类型
    if evt, ok := interface{}(event).(Event) {
        // 检查过滤条件
        if checkFilter(evt) {
            callHandler(event)
        }
    }
}
```

### 指针类型

事件类型必须使用指针来实现Event接口：

```go
type PlayerDamageEvent struct {
    event.BaseEvent
    Damage int
}

// ✅ 正确：使用指针
Observe(app, func(evt *PlayerDamageEvent) { })

// ❌ 错误：值类型不实现Event接口
Observe(app, func(evt PlayerDamageEvent) { })
```

## 性能特点

- **O(n) 过滤**: 监听器数量的线性扫描
- **即时发送**: EmitEvent立即调用所有匹配的监听器
- **延迟处理**: StoreEvent用于优化关键路径
- **无堆分配**: 事件对象由调用方管理

## 未来扩展方向

1. **事件优先级**: 支持监听器优先级
2. **事件传播**: 支持事件冒泡/捕获阶段
3. **事件重放**: 支持事件日志和重放
4. **性能优化**: 使用位集优化过滤性能
5. **调试工具**: 事件追踪和分析工具

## 文件清单

### 新增文件
- `pkg/ecs/event/event_base.go` (96 lines)
- `pkg/ecs/event/event_test.go` (336 lines)
- `pkg/ecs/observer.go` (56 lines)
- `pkg/ecs/observer_app_test.go` (390 lines)

### 修改文件
- `pkg/ecs/event/observer.go` (完全重写，227 lines)
- `pkg/ecs/application_core.go` (去除重复的EmitEvent/StoreEvent定义)

### 删除文件
- 旧的observer_test.go和observer_app_test.go

## 验证清单

- [x] Event接口设计完成
- [x] BaseEvent实现完成
- [x] Observer过滤系统完成
- [x] 应用层API完成
- [x] 事件包测试 (14/14) ✅
- [x] 应用层集成测试 (8/8) ✅
- [x] 全项目回归测试 (138/138) ✅
- [x] 不存在API冲突
- [x] 无编译警告
