# Observer Event System - Quick Reference

## Event 类型定义

```go
// Event 接口 - 所有事件必须实现
type Event interface {
    GetSource() EntityID      // 获取事件来源
    GetTarget() EntityID      // 获取事件目标
    SetSource(EntityID)       // 设置事件来源
    SetTarget(EntityID)       // 设置事件目标
}

// BaseEvent - 基础事件结构，包含source和target
type BaseEvent struct {
    Source EntityID
    Target EntityID
}
```

## 创建事件

```go
// 定义事件
type DamageEvent struct {
    event.BaseEvent
    Amount int
    Type   string
}

// 创建基础事件
BaseEvent{}                                    // 空事件
event.NewBaseEvent()                          // 空事件
event.NewBaseEventWithIDs(source, target)     // 带IDs

// 创建完整事件
evt := &DamageEvent{
    BaseEvent: event.NewBaseEventWithIDs(attacker, victim),
    Amount: 25,
    Type: "slash",
}
```

## 监听事件 - 包级API

```go
// 添加监听器到Observer
event.AddListener(observer, func(evt *EventType) {})
event.AddListenerForSource(observer, func(evt *EventType) {}, sourceEntity)
event.AddListenerForTarget(observer, func(evt *EventType) {}, targetEntity)
event.AddListenerForSourceAndTarget(observer, func(evt *EventType) {}, source, target)
event.AddListenerWithFilter(observer, func(evt *EventType) {}, customFilter)

// 发送事件
event.Emit(observer, evt)              // 立即触发监听器
event.Store(observer, evt)             // 存储事件
observer.ProcessStored()               // 处理所有存储的事件
```

## 监听事件 - Application API (推荐)

```go
// 所有事件
Observe(app, func(evt *EventType) {})

// 来自特定实体的事件
ObserveSource(app, func(evt *EventType) {}, sourceEntity)

// 针对特定实体的事件
ObserveTarget(app, func(evt *EventType) {}, targetEntity)

// 特定实体对的事件
ObserveSourceAndTarget(app, func(evt *EventType) {}, source, target)

// 自定义过滤
ObserveWithFilter(app, func(evt *EventType) {}, func(evt event.Event) bool {
    if dmg, ok := evt.(*DamageEvent); ok {
        return dmg.Amount > 10
    }
    return false
})

// 队列系统 (系统集成)
sys, queue := ObserveWithQueue(app, func(evt *EventType) {})
queue.Push(evt)          // 推送到队列
queue.ProcessAll(handler)  // 处理所有队列中的事件
```

## 发送事件

```go
// 立即触发监听器
EmitEvent(app, evt)

// 延迟处理
StoreEvent(app, evt)
app.ProcessStoredEvents()
```

## 事件特征检查

```go
evt := &DamageEvent{ ... }
baseEvt := &evt.BaseEvent

baseEvt.HasSource()     // 是否有来源
baseEvt.HasTarget()     // 是否有目标
baseEvt.IsBroadcast()   // 是否为广播 (无目标)
```

## 过滤工具函数

```go
// 内置过滤函数
event.SourceFiltered(entity)              // 来源过滤
event.TargetFiltered(entity)              // 目标过滤
event.SourceOrBroadcast(entity)           // 来源或广播

// 自定义过滤函数
type EventFilter func(Event) bool

customFilter := func(evt event.Event) bool {
    // 自定义过滤逻辑
    return true
}
```

## 完整示例

```go
package main

import (
    "enigma-ecs/pkg/ecs"
    "enigma-ecs/pkg/ecs/event"
)

// 定义事件
type PlayerDamageEvent struct {
    event.BaseEvent
    DamageAmount int
}

func main() {
    app := ecs.NewApplication()
    
    // 创建实体
    player := app.SpawnEntity()
    enemy := app.SpawnEntity()
    
    // 监听所有伤害事件
    ecs.Observe(app, func(evt *PlayerDamageEvent) {
        println("Someone took damage:", evt.DamageAmount)
    })
    
    // 监听针对player的伤害
    ecs.ObserveTarget(app, func(evt *PlayerDamageEvent) {
        println("Player took damage:", evt.DamageAmount)
    }, player)
    
    // 监听来自enemy的伤害
    ecs.ObserveSource(app, func(evt *PlayerDamageEvent) {
        println("Enemy dealt damage:", evt.DamageAmount)
    }, enemy)
    
    // 发送伤害事件
    dmgEvt := &PlayerDamageEvent{
        BaseEvent: event.NewBaseEventWithIDs(enemy, player),
        DamageAmount: 25,
    }
    ecs.EmitEvent(app, dmgEvt)
    
    // 延迟处理
    ecs.StoreEvent(app, dmgEvt)
    app.ProcessStoredEvents()
}
```

## 关键点

| 特性 | 说明 |
|------|------|
| Source | 事件发起者 (EntityID) |
| Target | 事件目标 (EntityID) |
| 广播 | Target为空时的事件 |
| 过滤 | 4种模式 + 自定义 |
| EmitEvent | 立即处理 |
| StoreEvent | 延迟处理 |
| T any | 通用泛型约束 |
| 指针类型 | 事件必须是指针 |

## 常见模式

### 1. 基础监听
```go
Observe(app, func(evt *MyEvent) {
    // 处理所有MyEvent
})
```

### 2. 实体特定事件
```go
// 来自hero的所有事件
ObserveSource(app, handler, hero)

// 针对boss的所有事件
ObserveTarget(app, handler, boss)

// hero-boss之间的事件
ObserveSourceAndTarget(app, handler, hero, boss)
```

### 3. 条件监听
```go
ObserveWithFilter(app, handler, func(evt event.Event) bool {
    if e, ok := evt.(*MyEvent); ok {
        return e.SomeField > threshold
    }
    return false
})
```

### 4. 多个监听器
```go
Observe(app, handler1)
ObserveSource(app, handler2, entity)
ObserveWithFilter(app, handler3, filter)
// 所有监听器都会收到匹配的事件
```

## 故障排查

### 事件没有被触发
- ✓ 检查是否调用了 `EmitEvent()`
- ✓ 检查监听器是否已注册
- ✓ 检查过滤条件是否正确
- ✓ 确保事件类型是指针 (`*EventType`)

### 过滤不工作
- ✓ 确保在 `ObserveSource/Target` 时使用了正确的实体
- ✓ 检查自定义过滤函数的逻辑
- ✓ 验证事件的 Source/Target 设置正确

### 编译错误
- ✓ 确保事件struct嵌入了 `event.BaseEvent`
- ✓ 事件处理函数参数必须是指针 `*EventType`
- ✓ 使用 `event.NewBaseEventWithIDs()` 构造BaseEvent

## 性能建议

1. 使用 `StoreEvent` + `ProcessStoredEvents` 批处理
2. 不要在回调中做重型计算
3. 使用自定义过滤减少回调次数
4. 避免在事件处理中修改系统
