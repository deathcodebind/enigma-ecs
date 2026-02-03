# 插件系统设计（Plugin System）

## 概述

插件系统提供了一种模块化的方式来扩展ECS应用的**可选**功能，允许开发者以组合的方式添加系统、资源等独立的组件。

**关键原则**：事件系统、日志系统等框架的**核心基础设施**始终保持内置，不需要插件化。

## 核心设计理念

### 0. 什么应该插件化，什么不应该

✅ **应该插件化**：
- 可选的、独立的功能模块（如计时系统）
- 特定领域的扩展（如图形渲染、物理引擎）
- 用户自定义的业务逻辑

❌ **不应该插件化**：
- **事件系统** - 所有系统都依赖的核心通信机制，频繁调用
- **日志系统** - 框架级诊断工具，内置全局访问
- **资源管理** - ECS 基础结构，各系统都需要

**理由**：
1. 为框架基础设施插件化会增加复杂度（需要频繁从app中读取）
2. 这些功能是全局的，不应该有运行时开关
3. 会导致不必要的设计权衡和性能开销

### 1. 简洁的接口设计

```go
type Plugin interface {
    Build(app PluginContext)
}
```

插件接口只有一个核心方法 `Build`，它接收一个 `PluginContext` 参数，通过这个上下文可以访问 `ApplicationBuilder` 并注册各种ECS组件。

### 2. 灵活的配置方式

插件系统支持两种使用方式：

#### 简单插件：直接实现 Plugin 接口

适用于不需要配置的插件，直接实现即可使用：

```go
type SimplePlugin struct{}

func (sp SimplePlugin) Build(app PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    builder.AddSystem("Startup", MySystem)
}

// 使用
app := ecs.NewApplicationBuilder().
    AddPlugin(SimplePlugin{}).  // 直接插入
    Build()
```

#### 可配置插件：使用 Builder 模式

适用于需要配置的插件，提供链式调用的配置接口：

```go
// 插件内部结构
type LogPlugin struct {
    prefix  string
    verbose bool
}

func (lp LogPlugin) Build(app PluginContext) {
    // 使用配置
}

// 插件构建器
type LogPluginBuilder struct {
    plugin LogPlugin
}

func NewLogPlugin() *LogPluginBuilder {
    return &LogPluginBuilder{
        plugin: LogPlugin{
            prefix:  "App",    // 默认值
            verbose: false,
        },
    }
}

func (lpb *LogPluginBuilder) WithPrefix(prefix string) *LogPluginBuilder {
    lpb.plugin.prefix = prefix
    return lpb
}

func (lpb *LogPluginBuilder) WithVerbose(verbose bool) *LogPluginBuilder {
    lpb.plugin.verbose = verbose
    return lpb
}

func (lpb *LogPluginBuilder) Build() Plugin {
    return lpb.plugin
}

// 使用
app := ecs.NewApplicationBuilder().
    AddPlugin(
        NewLogPlugin().
            WithPrefix("MyApp").
            WithVerbose(true).
            Build(),  // 通过 Builder 配置
    ).
    Build()
```

### 3. 组合模式（Plugins）

```go
type Plugins []Plugin  // Plugins 本身也是 Plugin
```

`Plugins` 是 `Plugin` 数组，它本身也实现了 `Plugin` 接口，支持：
- 将多个插件打包成一个插件集合
- 嵌套组合：插件集合中可以包含其他插件集合
- 统一的 `Build` 接口遍历调用所有子插件

### 4. 函数式插件（PluginFunc）

```go
type PluginFunc func(app PluginContext)
```

允许使用匿名函数快速创建插件，无需定义新类型。

## 使用方式

### 方式1：简单插件（直接使用）

```go
type TimePlugin struct{}

func (tp TimePlugin) Build(app PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    // 注册时间资源和系统
}

// 使用：直接插入，无需配置
app := ecs.NewApplicationBuilder().
    AddPlugin(TimePlugin{}).
    Build()
```

### 方式2：可配置插件（Builder 模式）

```go
// 创建并配置插件
logPlugin := NewLogPlugin().
    WithPrefix("MyApp").
    WithLevel(LogLevelDebug).
    Build()

app := ecs.NewApplicationBuilder().
    AddPlugin(logPlugin).
    Build()
```

### 方式3：混合使用

```go
app := ecs.NewApplicationBuilder().
    // 简单插件
    AddPlugin(TimePlugin{}).
    // 可配置插件
    AddPlugin(
        NewLogPlugin().
            WithPrefix("Game").
            Build(),
    ).
    // 函数式插件
    AddPlugin(PluginFunc(func(app PluginContext) {
        // 自定义逻辑
    })).
    Build()
```

### 方式4：嵌套组合

```go
corePlugins := plugin.NewPlugins(
    TimePlugin{},
    LogPlugin{},
)

graphicsPlugins := plugin.NewPlugins(
    RenderPlugin{},
    InputPlugin{},
)

// 组合成完整应用
allPlugins := plugin.NewPlugins(
    corePlugins,
    graphicsPlugins,
    MyGamePlugin{},
)

app := ecs.NewApplicationBuilder().
    AddPlugin(allPlugins).
    Build()
```

## Builder 模式最佳实践

### 1. 设置合理的默认值

```go
func NewLogPlugin() *LogPluginBuilder {
    return &LogPluginBuilder{
        plugin: LogPlugin{
            prefix:  "App",      // 默认前缀
            level:   LogLevelInfo, // 默认级别
            enabled: true,       // 默认启用
        },
    }
}
```

### 2. 使用链式调用

所有配置方法都返回 `*Builder`，支持链式调用：

```go
plugin := NewLogPlugin().
    WithPrefix("Game").
    WithLevel(LogLevelDebug).
    WithVerbose(true).
    Build()
```

### 3. 提供语义化的方法名

```go
// 好的命名
WithPrefix(prefix string)
WithLevel(level LogLevel)
Enabled(enabled bool)

// 避免
SetPrefix(prefix string)  // "With" 更符合 Builder 模式习惯
Config(key, value)        // 过于通用
```

### 4. 返回 Plugin 接口而非具体类型

```go
func (lpb *LogPluginBuilder) Build() Plugin {
    return lpb.plugin  // 返回接口类型
}
```

这样可以保持实现细节的封装。

## API 文档

### Plugin 接口

```go
type Plugin interface {
    Build(app PluginContext)
}
```

所有插件必须实现的接口。

**方法：**
- `Build(app PluginContext)`: 配置应用，可以注册系统、资源、事件监听器等

### PluginBuilder 接口

```go
type PluginBuilder interface {
    Build() Plugin
}
```

插件构建器接口，用于创建可配置的插件。

**方法：**
- `Build() Plugin`: 构建并返回配置好的插件

### PluginContext 接口

```go
type PluginContext interface {
    GetBuilder() interface{}
}
```

提供给插件的上下文，用于访问 `ApplicationBuilder`。

**方法：**
- `GetBuilder() interface{}`: 返回底层的 `ApplicationBuilder`（需要类型断言）

### Plugins 类型

```go
type Plugins []Plugin
```

插件集合，本身也实现了 `Plugin` 接口。

**方法：**
- `Build(app PluginContext)`: 遍历并构建所有子插件
- `Add(plugin Plugin)`: 添加单个插件
- `AddAll(plugins ...Plugin)`: 添加多个插件

**函数：**
- `NewPlugins(plugins ...Plugin) Plugins`: 创建新的插件集合

### PluginFunc 类型

```go
type PluginFunc func(app PluginContext)
```

函数式插件，允许使用匿名函数作为插件。

**方法：**
- `Build(app PluginContext)`: 执行函数

### ApplicationBuilder 扩展

```go
func (ab *ApplicationBuilder) AddPlugin(p plugin.Plugin) *ApplicationBuilder
func (ab *ApplicationBuilder) AddPlugins(plugins ...plugin.Plugin) *ApplicationBuilder
```

**方法：**
- `AddPlugin(p plugin.Plugin)`: 添加单个插件
- `AddPlugins(plugins ...plugin.Plugin)`: 添加多个插件

插件在 `Build()` 方法调用时按添加顺序执行。

## 完整示例

### 示例1：简单插件

```go
// 定义简单插件
type TimePlugin struct{}

func (tp TimePlugin) Build(app plugin.PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    // 注册时间系统
    builder.AddSystem("Update", TimeUpdateSystem)
}

// 使用
app := ecs.NewApplicationBuilder().
    AddPlugin(TimePlugin{}).
    Build()
```

### 示例2：可配置插件

```go
// 定义插件
type LogPlugin struct {
    prefix  string
    level   LogLevel
    verbose bool
}

func (lp LogPlugin) Build(app plugin.PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    // 使用配置注册日志系统
    builder.AddSystem("Startup", createLogSystem(lp.prefix, lp.level, lp.verbose))
}

// 定义 Builder
type LogPluginBuilder struct {
    plugin LogPlugin
}

func NewLogPlugin() *LogPluginBuilder {
    return &LogPluginBuilder{
        plugin: LogPlugin{
            prefix:  "App",
            level:   LogLevelInfo,
            verbose: false,
        },
    }
}

func (lpb *LogPluginBuilder) WithPrefix(prefix string) *LogPluginBuilder {
    lpb.plugin.prefix = prefix
    return lpb
}

func (lpb *LogPluginBuilder) WithLevel(level LogLevel) *LogPluginBuilder {
    lpb.plugin.level = level
    return lpb
}

func (lpb *LogPluginBuilder) WithVerbose(verbose bool) *LogPluginBuilder {
    lpb.plugin.verbose = verbose
    return lpb
}

func (lpb *LogPluginBuilder) Build() plugin.Plugin {
    return lpb.plugin
}

// 使用
app := ecs.NewApplicationBuilder().
    AddPlugin(
        NewLogPlugin().
            WithPrefix("MyGame").
            WithLevel(LogLevelDebug).
            WithVerbose(true).
            Build(),
    ).
    Build()
```

### 示例3：混合使用

```go
app := ecs.NewApplicationBuilder().
    // 简单插件
    AddPlugin(TimePlugin{}).
    AddPlugin(EventPlugin{}).
    // 可配置插件
    AddPlugin(
        NewLogPlugin().
            WithPrefix("Game").
            Build(),
    ).
    AddPlugin(
        NewSchedulePlugin().
            WithTargetFPS(60).
            WithFixedTimeStep(true).
            Build(),
    ).
    // 插件集合
    AddPlugins(GraphicsPlugins()...).
    Build()
```

## 内置插件（Built-in Plugins）

### TimePlugin

一个简单插件示例，展示无需配置的插件如何工作。

```go
type TimePlugin struct{}

func (tp TimePlugin) Build(app PluginContext) {
    // 注册时间系统
}

// 使用
app.AddPlugin(TimePlugin{})
```

**特点**：
- 直接实现 Plugin 接口
- 无需配置，可选功能
- 包含在 DefaultPlugins() 中

### 示例插件（仅供参考）

LogPlugin 和 SchedulePlugin 是为了演示 Builder 模式而创建的示例，**不建议用户使用**：

❌ **不应该创建的插件**：
- `LogPlugin` - 日志系统是内置的，使用 `app.EnableDebugLog()` 而不是插件
- `SchedulePlugin` - 调度系统是内置的，使用 `UpdateLoopConfig` 配置

这些示例存在的唯一目的是展示如何实现 Builder 模式，**真实项目应该直接使用框架的内置功能，而不是通过插件**。

## 内置系统（Always Built-in）

这些是始终可用的内置系统，不可插件化：

| 系统 | 说明 | 访问方式 |
|------|------|---------|
| **事件系统** | 核心通信机制，所有系统都依赖 | `app.Observe()`, `app.EmitNamedEvent()` |
| **日志系统** | 框架诊断和调试工具 | `app.EnableDebugLog()`, `pkg/log` |
| **资源管理** | ECS 基础结构 | `GetResource[T]()`, `SetResource()` |
| **命令系统** | 系统间通信 | 通过 system.Context.Commands |

## 高级特性

### 条件插件

```go
type ConditionalPlugin struct {
    plugin    Plugin
    condition func() bool
}

func (cp ConditionalPlugin) Build(app PluginContext) {
    if cp.condition() {
        cp.plugin.Build(app)
    }
}

// 使用示例
graphicsPlugin := NewConditionalPlugin(
    GraphicsPlugins(),
    func() bool { return runtime.GOOS != "wasm" },
)
```

### 可配置插件

```go
type ConfigurablePlugin interface {
    Plugin
    Configure(config map[string]interface{}) error
}

type SchedulePlugin struct {
    TargetFPS     int
    FixedTimeStep bool
}

func (sp SchedulePlugin) Build(app PluginContext) {
    // 根据配置构建调度系统
}
```

### 带优先级的插件

```go
type PluginWithPriority interface {
    Plugin
    Priority() int  // 数字越小越先执行
}
```

## 设计优势

1. **简洁性**: 单一的 `Build` 方法，易于理解和实现
2. **灵活性**: 支持自定义类型、函数式、集合等多种形式
3. **组合性**: Plugins 本身是 Plugin，支持无限嵌套
4. **解耦性**: 通过 PluginContext 抽象，插件不直接依赖具体实现
5. **可扩展性**: 容易添加新特性（条件插件、优先级等）

## 未来规划

1. **插件依赖管理**: 声明插件间的依赖关系
2. **插件热重载**: 运行时动态加载/卸载插件
3. **插件配置文件**: 通过配置文件启用/禁用插件
4. **插件市场**: 社区插件生态系统

## 示例

完整示例请参见 `examples/plugin_example/main.go`。
