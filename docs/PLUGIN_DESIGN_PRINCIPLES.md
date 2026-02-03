# 插件系统设计原则

## 核心哲学

### 什么应该插件化？什么不应该？

插件系统的目标是**扩展应用的可选功能**，而不是替代框架的核心基础设施。

## ✅ 适合插件化的功能

### 1. **独立的、可选的功能模块**

例如：**时间系统**（TimePlugin）

```go
type TimePlugin struct{}

func (tp TimePlugin) Build(app plugin.PluginContext) {
    // 注册计时相关资源和系统
}

// 使用者可以选择添加或不添加
app.AddPlugin(TimePlugin{})
```

**特点**：
- 功能完全独立，不被框架核心依赖
- 是可选的增强功能
- 使用者可以在构建应用时明确选择

### 2. **特定领域的扩展**

例如：图形渲染系统、物理引擎等

```go
// 用户可以选择添加图形支持
app.AddPlugin(RenderPlugin{})
   .AddPlugin(InputPlugin{})
```

### 3. **用户自定义业务逻辑**

```go
// 用户自己创建的插件
type GameLogicPlugin struct{}

func (glp GameLogicPlugin) Build(app plugin.PluginContext) {
    // 添加游戏特定的系统和资源
}

app.AddPlugin(GameLogicPlugin{})
```

## ❌ 不应该插件化的功能

### 1. **事件系统** - 核心通信机制

```go
// ✅ 正确：事件系统是内置的，始终可用
app.Observe("AttackEvent", func(evt any) { /* ... */ })
app.EmitNamedEvent("AttackEvent", attackData)
```

**理由**：
- 所有系统都依赖事件进行通信
- 频繁调用，性能敏感
- 不应该有"启用/禁用"的选择
- 如果是插件，会导致"事件系统插件未启用"的尴尬情况

### 2. **日志系统** - 框架诊断工具

```go
// ✅ 正确：日志系统是内置的
app.EnableDebugLog(log.LevelDebug)  // 框架级配置
```

**理由**：
- 框架级的全局诊断工具
- 需要全局访问，不应该依赖动态加载
- 插件化会导致无法记录插件的初始化过程本身
- 用户不应该在构建时"选择是否需要日志"

### 3. **资源管理系统** - ECS 基础结构

```go
// ✅ 正确：资源系统是内置的
RegisterResource[MyResource](app)
SetResource(app, myResource)
```

**理由**：
- 是 ECS 系统的基础
- 所有系统都需要读写资源
- 不存在"不使用资源"的情况

### 4. **命令系统** - 系统间通信

```go
// ✅ 正确：命令系统通过 system.Context 内置访问
func MySystem(ctx *system.Context) {
    cmd := ctx.Commands.Spawn()
    // ...
}
```

**理由**：
- 系统安全操作的机制
- 必须与系统调度深度集成
- 插件化会破坏调度的完整性

## 设计对比

### ❌ 如果强行插件化事件/日志系统

```go
// 问题1：如何启用插件本身的日志记录？
// 如果EventPlugin需要日志，但LogPlugin还没加载...

// 问题2：系统设计变得复杂
app := NewApplicationBuilder().
    AddPlugin(EventPlugin{}).      // 必需
    AddPlugin(LogPlugin{}).        // 必需
    AddPlugin(RenderPlugin{}).     // 可选
    Build()

// 问题3：性能开销
// 每次事件发送都需要检查插件是否已加载
if isPluginLoaded("event") {
    event.Emit(...)  // 多一层检查
}
```

### ✅ 内置系统的优势

```go
// 设计清晰：核心设施 vs 可选功能
app := NewApplicationBuilder().
    AddPlugin(RenderPlugin{}).     // 可选
    AddPlugin(PhysicsPlugin{}).    // 可选
    AddPlugin(MyGamePlugin{}).     // 可选
    // 事件、日志、资源等总是可用的
    Build()

// 性能优化
event.Emit(...)  // 直接调用，无额外检查

// 一致的体验
app.EnableDebugLog(...)  // 统一的日志接口
app.Observe(...)         // 统一的事件接口
```

## 实践指南

### ✅ 何时创建插件

- 功能是**完全可选**的
- 功能可以**独立工作**，不依赖其他插件
- 不同用户可能有**不同的需求**（有人要渲染，有人不要）
- 功能属于**特定领域**（图形、物理等）

```go
// 好的插件示例
type RenderPlugin struct{}      // 图形系统
type PhysicsPlugin struct{}     // 物理引擎
type InputPlugin struct{}       // 输入处理
```

### ❌ 何时不应创建插件

- 功能是**所有应用都需要**的
- 其他系统**依赖**这个功能
- 频繁的**性能敏感**调用
- **框架级**的基础设施

```go
// 不应该作为插件
type EventPlugin struct{}   // ❌ 所有系统都需要
type LogPlugin struct{}     // ❌ 框架诊断工具
type ResourcePlugin struct{} // ❌ ECS 基础
```

## 示例插件参考

### TimePlugin - ✅ 推荐的插件模式

```go
// TimePlugin 是推荐的插件示例
// 因为：
// 1. 完全可选（不是所有应用都需要计时）
// 2. 独立功能（不依赖其他插件）
// 3. 易于扩展（用户可以添加自己的计时逻辑）

type TimePlugin struct{}

func (tp TimePlugin) Build(app plugin.PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    builder.AddSystem("Startup", ...)
}
```

### LogPlugin - ❌ 仅供参考，不建议使用

```go
// LogPlugin 仅作为 Builder 模式演示
// 实际项目应该使用内置日志：

// ✅ 这样做
app.EnableDebugLog(log.LevelDebug)

// ❌ 不要这样做
app.AddPlugin(LogPlugin{})
```

## 验证清单

在决定是否将功能插件化时，问自己：

- [ ] 这个功能是**完全可选**的吗？
- [ ] 用户在**构建应用时就能选择**加载吗？
- [ ] 这个功能可以**独立工作**吗？
- [ ] 其他系统**不依赖**它吗？
- [ ] 没有这个功能，应用仍能**正常运行**吗？

如果所有答案都是"是"，那么可以考虑插件化。

如果任何答案是"否"，应该保持为内置功能。

## 总结

| 维度 | 插件化功能 | 内置功能 |
|------|----------|--------|
| 必需性 | 可选 | 必需 |
| 依赖关系 | 独立 | 被广泛依赖 |
| 性能影响 | 可接受额外检查 | 需要最佳性能 |
| 配置方式 | AddPlugin() | 直接方法 |
| 示例 | TimePlugin, RenderPlugin | Event, Log, Resource |
| 用户选择 | 明确添加 | 始终使用 |

**核心原则**：如有疑问，保持内置。更容易增加功能，也比试图移除紧耦合的内置功能要简单得多。
