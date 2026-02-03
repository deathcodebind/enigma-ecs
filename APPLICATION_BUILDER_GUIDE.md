# Application Builder 模式与运行机制

## 概述

Application 现已支持流行的 **Builder 模式**，提供了优雅的链式 API 来配置和运行应用程序。新的架构引入了两个内置的执行阶段（stage）：**startup** 和 **update**，以及基于 channel 的事件驱动退出机制。

## 核心特性

### 1. Builder 模式

使用 `ApplicationBuilder` 以链式方式构建应用：

```go
app := NewApplicationBuilder().
    AddStartupSystem(initSystem).
    AddUpdateSystem(gameLoopSystem).
    SetTargetFPS(60).
    Build()
```

### 2. 内置 Stage

- **startup**: 启动阶段，所有启动系统在应用启动时执行一次
- **update**: 更新阶段，所有更新系统在每一帧执行

### 3. Event-Driven Exit

应用通过基于 channel 的事件系统进行优雅退出：

```go
app.Exit()  // 触发应用退出
```

## API 文档

### ApplicationBuilder

#### 创建 Builder

```go
builder := NewApplicationBuilder()
```

#### 添加系统

```go
// 添加单个系统
builder.AddStartupSystem(sys1)
builder.AddUpdateSystem(sys2)

// 添加多个系统
builder.AddStartupSystems(sys1, sys2, sys3)
builder.AddUpdateSystems(sys4, sys5)
```

#### 配置更新循环

```go
// 设置目标帧率
builder.SetTargetFPS(60)

// 设置完整配置
config := &UpdateLoopConfig{
    TargetFPS:      60,
    MaxDeltaTime:   100 * time.Millisecond,
    UseFixedUpdate: false,
}
builder.SetUpdateLoopConfig(config)
```

#### 获取应用实例

```go
app := builder.GetApplication()  // 在 Build() 前获取
```

#### 构建

```go
app := builder.Build()
```

#### 构建并运行

```go
err := builder.Run()
```

### UpdateLoopConfig

```go
type UpdateLoopConfig struct {
    TargetFPS      int           // 目标帧率（0表示无限制）
    MaxDeltaTime   time.Duration // 最大帧时间
    UseFixedUpdate bool          // 是否使用固定时间步长
}
```

获取默认配置：

```go
config := DefaultUpdateLoopConfig()  // FPS=60, MaxDeltaTime=100ms
```

### Application 退出相关 API

#### 触发退出

```go
app.Exit()  // 关闭退出通道
```

#### 获取退出通道

```go
exitChan := app.GetAppExitChannel()  // <-chan struct{}

// 用于 select 多路复用
select {
case <-exitChan:
    // 应用已退出
case <-otherChan:
    // 处理其他信号
}
```

### Dispatcher 新增 API

#### 获取指定 Stage

```go
stage := app.GetDispatcher().GetStage(StageName)
if stage != nil {
    systems := stage.GetSystems()
}
```

#### 仅执行特定 Stage

```go
// 只执行 startup 阶段
app.GetDispatcher().UpdateWithStageName(StartupStageName)

// 只执行 update 阶段
app.GetDispatcher().UpdateWithStageName(UpdateStageName)
```

### AppExit 事件

```go
type AppExit struct {
    event.BaseEvent
    ExitCode int
    Reason   string
}

// 发送并退出
exitEvt := &AppExit{
    ExitCode: 0,
    Reason:   "normal exit",
}
exitEvt.Emit(app)
```

## 使用示例

### 基础示例：创建并运行应用

```go
package main

import (
    "enigma-ecs/pkg/ecs"
    "enigma-ecs/pkg/ecs/command"
)

type InitSystem struct{}

func (s *InitSystem) Run(cmd *command.Commands) {
    println("系统初始化")
}

type GameSystem struct{
    app *ecs.Application
}

func (s *GameSystem) Run(cmd *command.Commands) {
    println("游戏运行中...")
}

func main() {
    gameLoop := &GameSystem{}
    
    app := NewApplicationBuilder().
        AddStartupSystem(&InitSystem{}).
        AddUpdateSystem(gameLoop).
        SetTargetFPS(60).
        Build()
    
    gameLoop.app = app
    
    // 运行应用（阻塞直到退出）
    if err := builder.Run(); err != nil {
        panic(err)
    }
}
```

### 示例：使用事件触发退出

```go
type PlayerDiedEvent struct {
    ecs.event.BaseEvent
}

type GameLoopSystem struct {
    app *ecs.Application
}

func (s *GameLoopSystem) Run(cmd *command.Commands) {
    // 监听玩家死亡事件
    ecs.Observe(s.app, func(evt *PlayerDiedEvent) {
        // 当玩家死亡时，发送 AppExit 事件
        exitEvt := &ecs.AppExit{
            ExitCode: 0,
            Reason:   "player died - game over",
        }
        exitEvt.Emit(s.app)
    })
}

func main() {
    app := NewApplicationBuilder().
        AddStartupSystem(&InitSystem{}).
        AddUpdateSystem(&GameLoopSystem{app: app}).
        SetTargetFPS(60).
        Build()
    
    builder.Run()  // 阻塞直到玩家死亡
}
```

### 示例：手动执行特定阶段

```go
app := builder.Build()

// 仅执行启动阶段
app.GetDispatcher().UpdateWithStageName(ecs.StartupStageName)

// 循环执行更新阶段
for {
    app.GetDispatcher().UpdateWithStageName(ecs.UpdateStageName)
    
    // 检查是否应该退出
    select {
    case <-app.GetAppExitChannel():
        break
    default:
    }
}
```

### 示例：自定义 FPS 配置

```go
config := &ecs.UpdateLoopConfig{
    TargetFPS:      30,           // 30 FPS
    MaxDeltaTime:   50 * time.Millisecond,
    UseFixedUpdate: true,         // 使用固定时间步长
}

app := NewApplicationBuilder().
    AddStartupSystem(&InitSystem{}).
    AddUpdateSystem(&GameLoopSystem{}).
    SetUpdateLoopConfig(config).
    Build()

builder.Run()
```

## 执行流程

### 应用启动流程

```
1. NewApplicationBuilder()          创建 builder
2. AddStartupSystem(...)            添加启动系统
3. AddUpdateSystem(...)             添加更新系统
4. SetTargetFPS(...)                配置帧率
5. Build()                          构建应用
   ├─ 创建 startup stage
   ├─ 添加所有启动系统
   ├─ 创建 update stage
   └─ 添加所有更新系统
6. Run()                            运行应用
   ├─ 执行 startup 阶段（一次）
   └─ 循环执行 update 阶段（直到退出）
```

### 运行循环

```
Run() {
    // 1. 执行启动阶段
    Dispatcher.UpdateWithStageName(StartupStageName)
    
    // 2. 获取退出通道
    exitChan := app.GetAppExitChannel()
    
    // 3. 根据 FPS 创建 ticker
    ticker := time.NewTicker(frameTime)
    
    // 4. 运行更新循环
    for {
        select {
        case <-exitChan:
            // 收到退出信号，停止循环
            return nil
            
        case <-ticker.C:
            // 执行更新阶段
            Dispatcher.UpdateWithStageName(UpdateStageName)
            
            // 处理存储的事件
            ProcessStoredEvents()
        }
    }
}
```

## 事件系统集成

### 使用 Observer 事件监听

```go
// 监听 AppExit 事件
Observe(app, func(evt *ecs.AppExit) {
    println("应用即将退出:", evt.Reason)
})

// 发送 AppExit 事件
exitEvt := &ecs.AppExit{
    ExitCode: 1,
    Reason:   "error occurred",
}
EmitEvent(app, exitEvt)

// 同时触发应用退出
app.Exit()
```

## 最佳实践

### 1. 分离初始化和游戏循环

```go
initSys := &InitSystem{}
gameSys := &GameSystem{}

builder := NewApplicationBuilder().
    AddStartupSystem(initSys).         // 仅在启动执行
    AddUpdateSystem(gameSys).          // 每帧执行
    Build()
```

### 2. 使用事件驱动的优雅退出

```go
type QuitSystem struct {
    app *ecs.Application
}

func (s *QuitSystem) Run(cmd *command.Commands) {
    // 检查退出条件
    if shouldQuit() {
        s.app.Exit()
    }
}
```

### 3. 配置适当的 FPS

```go
// 对于图形应用：60 FPS
builder.SetTargetFPS(60)

// 对于服务器应用：更低的 FPS
builder.SetTargetFPS(10)

// 对于实时应用：无限制
builder.SetTargetFPS(0)
```

### 4. 处理存储的事件

```go
// 在更新循环中
func (s *GameSystem) Run(cmd *command.Commands) {
    // 存储需要延迟处理的事件
    ecs.StoreEvent(s.app, someEvent)
    
    // ProcessStoredEvents 会在每个 update 后自动调用
}
```

## 性能考虑

1. **FPS 限制**: 设置合适的 FPS 以平衡性能和响应性
2. **固定时间步长**: 使用 `UseFixedUpdate=true` 来保证物理模拟的确定性
3. **事件批处理**: 使用 `StoreEvent` 进行批处理以减少开销

## 常见问题

### Q: 如何在 startup 和 update 之间共享数据？

A: 使用 Application 的资源存储系统：

```go
type GameState struct {
    Level int
}

// 在 startup 系统中初始化
func (s *InitSystem) Run(cmd *command.Commands) {
    app.GetResourceStore().Insert(&GameState{Level: 1})
}

// 在 update 系统中访问
func (s *GameSystem) Run(cmd *command.Commands) {
    state := app.GetResourceStore().Get(&GameState{})
}
```

### Q: 如何同时运行多个 update 系统？

A: 添加多个系统到 update 阶段：

```go
builder.
    AddUpdateSystem(physicsSystem).
    AddUpdateSystem(renderSystem).
    AddUpdateSystem(inputSystem)
```

### Q: 如何优雅地关闭应用？

A: 使用 `AppExit` 事件或直接调用 `Exit()`：

```go
// 方式 1：发送事件
exitEvt := &ecs.AppExit{
    ExitCode: 0,
    Reason:   "user quit",
}
exitEvt.Emit(app)

// 方式 2：直接调用
app.Exit()
```

### Q: 如何处理应用退出时的清理工作？

A: 监听 `AppExit` 事件：

```go
Observe(app, func(evt *ecs.AppExit) {
    // 保存游戏状态
    // 关闭资源
    // 记录日志
    println("清理资源，退出代码:", evt.ExitCode)
})
```

## 总结

新的 Builder 模式提供了：

- ✅ **清晰的配置** - 链式 API，易于理解
- ✅ **明确的执行顺序** - startup 然后 update
- ✅ **灵活的控制** - 事件驱动的优雅退出
- ✅ **高效的运行** - 基于 FPS 的帧率控制
- ✅ **易于测试** - 可以分离执行各个阶段

这使得创建复杂的 ECS 应用变得简单而优雅！
