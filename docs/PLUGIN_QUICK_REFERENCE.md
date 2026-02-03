# Plugin Builder 快速参考

## 创建插件的两种方式

### 1. 简单插件（Simple Plugin）

**何时使用**：插件不需要配置参数

```go
// 定义
type MyPlugin struct{}

func (mp MyPlugin) Build(app plugin.PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    // 注册系统、资源等
    builder.AddSystem("Update", MySystem)
}

// 使用
app.AddPlugin(MyPlugin{})
```

### 2. 可配置插件（Configurable Plugin with Builder）

**何时使用**：插件需要配置参数（如：前缀、级别、开关等）

```go
// 1. 定义插件（内部结构）
type MyPlugin struct {
    option1 string
    option2 int
}

func (mp MyPlugin) Build(app plugin.PluginContext) {
    // 使用 mp.option1 和 mp.option2
}

// 2. 定义 Builder
type MyPluginBuilder struct {
    plugin MyPlugin
}

// 3. 构造函数（设置默认值）
func NewMyPlugin() *MyPluginBuilder {
    return &MyPluginBuilder{
        plugin: MyPlugin{
            option1: "default",
            option2: 42,
        },
    }
}

// 4. 配置方法（链式调用）
func (mpb *MyPluginBuilder) WithOption1(value string) *MyPluginBuilder {
    mpb.plugin.option1 = value
    return mpb
}

func (mpb *MyPluginBuilder) WithOption2(value int) *MyPluginBuilder {
    mpb.plugin.option2 = value
    return mpb
}

// 5. Build 方法
func (mpb *MyPluginBuilder) Build() plugin.Plugin {
    return mpb.plugin
}

// 使用
app.AddPlugin(
    NewMyPlugin().
        WithOption1("custom").
        WithOption2(100).
        Build(),
)
```

## 命名规范

| 元素 | 命名规范 | 示例 |
|------|---------|------|
| 插件类型 | `XxxPlugin` | `LogPlugin`, `TimePlugin` |
| Builder 类型 | `XxxPluginBuilder` | `LogPluginBuilder` |
| 构造函数 | `NewXxx()` | `NewLogPlugin()` |
| 配置方法 | `WithXxx()` | `WithPrefix()`, `WithLevel()` |
| 布尔开关 | `Enabled()` / `Disabled()` | `Enabled(true)` |

## 使用模式

### 模式 1：直接使用默认配置

```go
app.AddPlugin(NewLogPlugin().Build())
```

### 模式 2：自定义部分配置

```go
app.AddPlugin(
    NewLogPlugin().
        WithPrefix("Game").
        Build(),
)
```

### 模式 3：完全自定义

```go
app.AddPlugin(
    NewLogPlugin().
        WithPrefix("Debug").
        WithLevel(LogLevelTrace).
        WithVerbose(true).
        Build(),
)
```

### 模式 4：混合简单和可配置插件

```go
app := ecs.NewApplicationBuilder().
    AddPlugin(TimePlugin{}).  // 简单插件
    AddPlugin(
        NewLogPlugin().       // 可配置插件
            WithPrefix("App").
            Build(),
    ).
    Build()
```

## 内置插件

| 插件 | 类型 | 用途 |
|------|------|------|
| `TimePlugin` | 简单 | 时间系统 |
| `LogPlugin` | 可配置 | 日志系统 |
| `SchedulePlugin` | 可配置 | 调度系统 |

### LogPlugin 配置

```go
NewLogPlugin().
    WithPrefix("MyApp").        // 日志前缀
    WithLevel(LogLevelDebug).   // 日志级别
    Enabled(true).              // 是否启用
    Build()
```

### SchedulePlugin 配置

```go
NewSchedulePlugin().
    WithTargetFPS(60).                    // 目标帧率
    WithFixedTimeStep(true).              // 固定时间步长
    WithMaxDeltaTime(100*time.Millisecond). // 最大帧时间
    Build()
```

## 最佳实践

### ✅ 推荐

1. **简单插件直接实现 Plugin**
   ```go
   type SimplePlugin struct{}
   func (sp SimplePlugin) Build(app plugin.PluginContext) { ... }
   ```

2. **复杂插件使用 Builder 模式**
   ```go
   NewComplexPlugin().WithOption(...).Build()
   ```

3. **设置合理的默认值**
   ```go
   func NewMyPlugin() *MyPluginBuilder {
       return &MyPluginBuilder{
           plugin: MyPlugin{
               option: "reasonable_default",
           },
       }
   }
   ```

4. **使用 `With` 前缀命名配置方法**
   ```go
   WithPrefix(...) ✅
   SetPrefix(...) ❌
   ```

### ❌ 避免

1. **不要为简单插件创建 Builder**
   ```go
   // 不需要
   type SimplePluginBuilder struct{}
   ```

2. **不要返回具体类型**
   ```go
   // 避免
   func (b *Builder) Build() MyPlugin { ... }
   
   // 推荐
   func (b *Builder) Build() plugin.Plugin { ... }
   ```

3. **不要忘记设置默认值**
   ```go
   // 避免
   func NewMyPlugin() *MyPluginBuilder {
       return &MyPluginBuilder{}  // 空结构体
   }
   ```

## 快速开始

### 1. 创建简单插件

```bash
# 1. 定义插件
type MySimplePlugin struct{}

func (msp MySimplePlugin) Build(app plugin.PluginContext) {
    builder := app.GetBuilder().(*ecs.ApplicationBuilder)
    builder.AddSystem("Update", MySystem)
}

# 2. 使用
app.AddPlugin(MySimplePlugin{})
```

### 2. 创建可配置插件

```bash
# 1. 复制模板
cp examples/plugin_template/configurable.go my_plugin.go

# 2. 修改插件名称和配置选项

# 3. 使用
app.AddPlugin(NewMyPlugin().WithOption(...).Build())
```

## 常见问题

**Q: 什么时候使用 Builder 模式？**
A: 当插件需要 2 个以上配置参数时

**Q: Builder 必须是指针接收者吗？**
A: 是的，这样可以支持链式调用

**Q: 可以同时实现 Plugin 和 PluginBuilder 吗？**
A: 不推荐，会导致方法签名冲突

**Q: 如何禁用某个插件？**
A: 使用 `Enabled(false)` 或简单地不添加该插件

## 更多示例

查看完整示例：
- `examples/plugin_example/main.go` - 基础示例
- `pkg/ecs/plugin/builtin.go` - 内置插件实现
- `pkg/ecs/plugin/plugin_test.go` - 测试用例
