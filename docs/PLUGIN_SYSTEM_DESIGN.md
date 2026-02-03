# Version 0.1.2 - Plugin System Design

## 目标

设计并实现一个灵活的插件系统，支持图形化和其他功能的无侵入式扩展。

## 核心概念

### 1. Plugin 接口

插件是可以向 Application 添加功能的模块。

```go
type Plugin interface {
    // Name 返回插件名称（唯一标识）
    Name() string
    
    // Build 在应用构建时调用，可以注册资源、系统等
    Build(app *Application) error
    
    // Priority 返回插件优先级（数字越小越早执行）
    Priority() int
}
```

### 2. 插件管理器

```go
type PluginManager struct {
    plugins []Plugin
    built   bool
}
```

### 3. 扩展点 (Extension Points)

应用在特定阶段提供扩展点，插件可以在这些点注入功能：

- **PreStartup**: 应用启动前
- **PostStartup**: 应用启动后
- **PreUpdate**: 每帧更新前
- **PostUpdate**: 每帧更新后
- **PreRender**: 渲染前（为图形系统预留）
- **PostRender**: 渲染后（为图形系统预留）
- **Cleanup**: 应用关闭时

## 设计原则

1. **非侵入式**: 插件不应修改核心 ECS 代码
2. **组合优于继承**: 通过组合功能而非继承
3. **声明式配置**: 插件通过声明式 API 配置
4. **延迟初始化**: 插件在需要时才初始化
5. **依赖管理**: 插件可以声明依赖关系

## 插件类型

### 内置插件示例

1. **TimePlugin**: 时间管理（已实现为内置功能）
2. **LogPlugin**: 日志系统
3. **InputPlugin**: 输入处理（为图形系统预留）
4. **RenderPlugin**: 渲染系统（为图形系统预留）
5. **PhysicsPlugin**: 物理系统（可选）

### 图形化插件架构

```
Application
    ├── CorePlugin (ECS核心)
    ├── TimePlugin (时间)
    ├── InputPlugin (输入)
    │   ├── Keyboard
    │   ├── Mouse
    │   └── Gamepad
    └── RenderPlugin (渲染)
        ├── WindowSystem
        ├── SpriteRenderer
        ├── MeshRenderer
        └── Camera
```

## 实施计划

### Phase 1: 核心插件系统
- [ ] Plugin 接口定义
- [ ] PluginManager 实现
- [ ] ApplicationBuilder 集成插件
- [ ] 扩展点机制

### Phase 2: 内置插件重构
- [ ] 将 Time 提取为 TimePlugin
- [ ] 将 Log 提取为 LogPlugin
- [ ] 创建插件示例

### Phase 3: 图形化准备
- [ ] 定义 RenderPlugin 接口
- [ ] 定义 InputPlugin 接口
- [ ] 创建插件配置系统

### Phase 4: 高级特性
- [ ] 插件依赖管理
- [ ] 插件热加载（可选）
- [ ] 插件配置文件支持

## API 设计

### 使用示例

```go
func main() {
    app := ecs.NewApplicationBuilder().
        AddPlugin(TimePlugin{}).
        AddPlugin(LogPlugin{Level: log.LevelInfo}).
        AddPlugin(MyCustomPlugin{}).
        SetTargetFPS(60).
        Build()
    
    app.Run()
}
```

### 插件实现示例

```go
type TimePlugin struct{}

func (p TimePlugin) Name() string { return "time" }
func (p TimePlugin) Priority() int { return 0 }

func (p TimePlugin) Build(app *Application) error {
    // 注册 Time 资源
    RegisterResource[Time](app)
    
    // 添加时间更新系统
    app.AddSystemToStage("PreUpdate", UpdateTimeSystem)
    
    return nil
}
```

## 兼容性考虑

- 保持现有 API 向后兼容
- 插件系统为可选功能
- 不使用插件时性能无影响
- 渐进式迁移路径

## 性能目标

- 插件查找: O(1)
- 插件初始化: 一次性开销
- 运行时开销: 零额外开销
- 内存占用: 最小化
