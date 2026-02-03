# Plugin Builder 模式实现总结

## 新增功能

本次更新为插件系统增加了 **Plugin Builder 模式**，使插件同时支持：
1. **简单插件**：直接实现 `Plugin` 接口，无需配置
2. **可配置插件**：通过 Builder 模式提供链式配置接口

## 核心设计

### 1. PluginBuilder 接口

```go
type PluginBuilder interface {
    Build() Plugin
}
```

用于创建可配置的插件，支持链式调用配置参数。

### 2. 两种插件形式

#### 简单插件（Simple Plugin）

适用于不需要配置的插件：

```go
type SimplePlugin struct{}

func (sp SimplePlugin) Build(app PluginContext) {
    // 直接实现逻辑
}

// 使用
app.AddPlugin(SimplePlugin{})
```

#### 可配置插件（Configurable Plugin）

适用于需要灵活配置的插件：

```go
// 1. 定义插件结构（私有字段）
type LogPlugin struct {
    prefix  string
    verbose bool
}

func (lp LogPlugin) Build(app PluginContext) {
    // 使用配置
}

// 2. 定义 Builder
type LogPluginBuilder struct {
    plugin LogPlugin
}

// 3. 提供构造函数（设置默认值）
func NewLogPlugin() *LogPluginBuilder {
    return &LogPluginBuilder{
        plugin: LogPlugin{
            prefix:  "App",    // 默认值
            verbose: false,
        },
    }
}

// 4. 提供配置方法（链式调用）
func (lpb *LogPluginBuilder) WithPrefix(prefix string) *LogPluginBuilder {
    lpb.plugin.prefix = prefix
    return lpb
}

func (lpb *LogPluginBuilder) WithVerbose(verbose bool) *LogPluginBuilder {
    lpb.plugin.verbose = verbose
    return lpb
}

// 5. 实现 Build 方法
func (lpb *LogPluginBuilder) Build() Plugin {
    return lpb.plugin
}

// 使用
app.AddPlugin(
    NewLogPlugin().
        WithPrefix("Game").
        WithVerbose(true).
        Build(),
)
```

## 使用示例

### 示例 1：简单插件

```go
// 定义
type TimePlugin struct{}

func (tp TimePlugin) Build(app plugin.PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    builder.AddSystem("Update", TimeSystem)
}

// 使用
app := ecs.NewApplicationBuilder().
    AddPlugin(TimePlugin{}).  // 直接插入
    Build()
```

### 示例 2：可配置插件

```go
// 使用 Builder 配置
app := ecs.NewApplicationBuilder().
    AddPlugin(
        NewLogPlugin().
            WithPrefix("MyApp").
            WithLevel(LogLevelDebug).
            Build(),
    ).
    AddPlugin(
        NewSchedulePlugin().
            WithTargetFPS(120).
            WithFixedTimeStep(true).
            Build(),
    ).
    Build()
```

### 示例 3：混合使用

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
    // 插件集合
    AddPlugins(CorePlugins()...).
    Build()
```

## 内置示例插件

### 1. TimePlugin（简单插件）

```go
type TimePlugin struct{}

func (tp TimePlugin) Build(app PluginContext) {
    // 注册时间资源和更新系统
}
```

### 2. LogPlugin（可配置插件）

```go
// 配置选项
- prefix: 日志前缀
- level: 日志级别
- enabled: 是否启用

// 使用
NewLogPlugin().
    WithPrefix("MyApp").
    WithLevel(LogLevelDebug).
    Enabled(true).
    Build()
```

### 3. SchedulePlugin（可配置插件）

```go
// 配置选项
- targetFPS: 目标帧率
- fixedTimeStep: 是否使用固定时间步长
- maxDeltaTime: 最大帧时间

// 使用
NewSchedulePlugin().
    WithTargetFPS(60).
    WithFixedTimeStep(true).
    WithMaxDeltaTime(100 * time.Millisecond).
    Build()
```

## Builder 模式最佳实践

### 1. 设置合理的默认值

```go
func NewLogPlugin() *LogPluginBuilder {
    return &LogPluginBuilder{
        plugin: LogPlugin{
            prefix:  "App",      // 合理的默认值
            level:   LogLevelInfo,
            enabled: true,
        },
    }
}
```

### 2. 使用 `With` 前缀命名

```go
// 推荐
WithPrefix(prefix string)
WithLevel(level LogLevel)

// 避免
SetPrefix(prefix string)
Prefix(prefix string)
```

### 3. 返回 Plugin 接口

```go
func (lpb *LogPluginBuilder) Build() Plugin {
    return lpb.plugin  // 返回接口，保持封装
}
```

### 4. 支持链式调用

所有配置方法返回 `*Builder`：

```go
func (lpb *LogPluginBuilder) WithPrefix(prefix string) *LogPluginBuilder {
    lpb.plugin.prefix = prefix
    return lpb  // 返回自身
}
```

## 测试覆盖

新增测试用例：
- ✅ `TestBuilderPattern` - 测试 Builder 模式基本功能
- ✅ `TestPluginBuilderChaining` - 测试链式调用
- ✅ `TestPluginBuilderWithSimplePlugin` - 测试简单插件与可配置插件混合使用

所有测试通过率：**100%** (10/10)

## 文件变更

### 新增
- `pkg/ecs/plugin/plugin.go` - 添加 `PluginBuilder` 接口
- `pkg/ecs/plugin/builtin.go` - 内置插件示例（LogPlugin, SchedulePlugin）

### 修改
- `pkg/ecs/plugin/plugin_test.go` - 新增 Builder 模式测试
- `examples/plugin_example/main.go` - 更新示例展示 Builder 用法
- `docs/PLUGIN_SYSTEM.md` - 更新文档说明 Builder 模式

## 优势

1. **灵活性**: 同时支持简单插件和复杂可配置插件
2. **易用性**: 简单插件无需 Builder，直接使用
3. **可读性**: 链式调用清晰表达配置意图
4. **扩展性**: 易于添加新的配置选项
5. **类型安全**: 编译期类型检查，避免运行时错误

## 未来扩展

1. **验证机制**: 在 `Build()` 中验证配置有效性
2. **配置文件**: 支持从文件读取插件配置
3. **预设配置**: 提供常用配置的快捷方法
4. **配置继承**: 支持从现有配置创建新配置

## 示例运行

```bash
cd examples/plugin_example
go run main.go
```

输出：
```
=== Plugin System Example ===

Example 1: Simple plugin (no configuration)

Example 2: Configurable plugin (with builder)

--- Running application ---
[MyApp] Log plugin initialized (verbose mode)
[Stats] Frame: 30/60
[Stats] Frame: 60/60

=== Plugin System Example Complete ===
```

## 总结

Plugin Builder 模式成功实现了灵活的插件配置机制，在保持简单插件易用性的同时，为复杂插件提供了强大的配置能力。这种设计符合"简单的事情简单做，复杂的事情也能做"的原则。
