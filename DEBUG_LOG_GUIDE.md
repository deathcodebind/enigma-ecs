# ECS 框架调试日志使用指南

## 概述

日志系统已集成到 ECS 框架中作为内置的调试工具。只需一行代码即可启用框架级别的调试日志，无需手动配置。

## 快速开始

### 最简单的方式：启用调试日志

```go
import (
    "enigma-ecs/pkg/ecs"
    "enigma-ecs/pkg/log"
)

func main() {
    // 一行代码启用调试日志！
    builder := ecs.NewApplicationBuilder().
        EnableDebugLog(log.LevelInfo).
        SetTargetFPS(60)
    
    app := builder.GetApplication()
    // ... 正常开发应用
    builder.Run()
}
```

## Application 调试日志 API

### EnableDebugLog(level log.Level)

启用框架调试日志。

**参数**:
- `level`: 日志级别（LevelTrace, LevelDebug, LevelInfo 等）

**效果**:
- 自动添加 stdout 处理器
- 自动订阅所有 ECS 框架核心包
- 设置指定的日志级别

**示例**:
```go
// 只看关键事件（最少日志）
builder.EnableDebugLog(log.LevelInfo)

// 看详细的开发信息
builder.EnableDebugLog(log.LevelDebug)

// 深度调试，看完整执行流程
builder.EnableDebugLog(log.LevelTrace)
```

### DisableDebugLog()

禁用框架调试日志。

```go
app.DisableDebugLog()
```

### IsDebugEnabled()

检查调试日志是否启用。

```go
if app.IsDebugEnabled() {
    log.Info("myapp", "Debug logging is active")
}
```

## 日志级别选择

| 级别 | 用途 | 何时使用 |
|------|------|----------|
| **LevelInfo** | 应用生命周期事件 | 生产环境、基础调试 |
| **LevelDebug** | 实体/组件操作、构建过程 | 开发环境、集成测试 |
| **LevelTrace** | 每帧系统执行、批次处理 | 性能分析、深度调试 |

## 在你的应用中添加自定义日志

虽然框架自动记录，但你也可以为自己的代码添加日志：

```go
import "enigma-ecs/pkg/log"

func main() {
    builder := ecs.NewApplicationBuilder().EnableDebugLog(log.LevelInfo)
    
    // 订阅你的应用包，这样框架启用日志时你的日志也会显示
    log.Subscribe("myapp")
    
    // 在你的系统中使用日志
    mysystem := system.SystemFunc(func(cmd *command.Commands) {
        log.Info("myapp", "Initializing game world")
        // ...
    })
}
```

## 完整示例

### 示例 1: 基本使用（Info 级别）

```go
package main

import (
    "enigma-ecs/pkg/ecs"
    "enigma-ecs/pkg/ecs/command"
    "enigma-ecs/pkg/ecs/store"
    "enigma-ecs/pkg/ecs/system"
    "enigma-ecs/pkg/log"
)

type Position struct {
    X, Y float64
}

func main() {
    // 启用 Info 级调试日志
    builder := ecs.NewApplicationBuilder().
        EnableDebugLog(log.LevelInfo).
        SetTargetFPS(60)

    app := builder.GetApplication()

    store.Register[Position]()

    startup := system.SystemFunc(func(cmd *command.Commands) {
        entity := cmd.Spawn()
        cmd.AddComponent(entity, 0, Position{X: 10, Y: 20})
    })

    builder.AddSystem("startup", startup)
    builder.Run()
}
```

**输出**:
```
15:58:56.300  [ecs.app] INFO: Debug logging enabled
      level: INFO
15:58:56.301  [ecs.app] INFO: Starting application
15:58:56.301  [ecs.builder] INFO: Application built successfully
      stageCount: 1
...
```

### 示例 2: 开发调试（Debug 级别）

```go
builder.EnableDebugLog(log.LevelDebug)
```

**额外输出**:
```
15:58:56.905  [ecs.builder] DEBUG: Building application
15:58:56.905  [ecs.builder] DEBUG: Registering stage
      stage: startup
      systemCount: 1
15:58:56.905    [ecs.commands] DEBUG: Queuing spawn command
        entityID: {0 1}
```

### 示例 3: 完整跟踪（Trace 级别）

```go
builder.EnableDebugLog(log.LevelTrace)
```

**额外输出**:
```
15:58:56.037  [ecs.dispatcher] TRACE: Executing system entries
      count: 1
15:58:56.037    [ecs.dispatcher] TRACE: Executing batch
        batchIndex: 0
        systemCount: 1
15:58:56.037    [ecs.commands] TRACE: Queuing add component
        entityID: {0 1}
        componentID: 1
```

## 框架日志包

启用调试日志后，以下 ECS 框架包会被自动订阅：

| 包名 | 内容 |
|------|------|
| `ecs.app` | 应用启动、主循环、退出 |
| `ecs.builder` | 构建过程、stage 注册 |
| `ecs.dispatcher` | 系统执行、批次处理 |
| `ecs.commands` | 实体/组件操作 |
| `ecs.event` | 事件监听器、发射 |

## 集成测试中使用

```go
func TestGameLogic(t *testing.T) {
    builder := ecs.NewApplicationBuilder().
        EnableDebugLog(log.LevelDebug). // 在测试中看详细日志
        SetTargetFPS(1000)              // 快速测试

    app := builder.GetApplication()
    // ... 运行测试
}
```

## 性能考虑

1. **生产环境**: 不调用 `EnableDebugLog()` 或使用 `LevelInfo`，性能影响最小
2. **开发环境**: 使用 `LevelDebug`，获得充分的调试信息
3. **性能分析**: 使用 `LevelTrace` 了解完整执行流程
4. **禁用日志**: 调用 `app.DisableDebugLog()` 关闭日志处理

## 常见问题

**Q: 如何只看特定包的日志？**
A: 使用 `log.Subscribe("package.name")` 来过滤包

**Q: 日志输出到哪里？**
A: 默认输出到 stdout。如果需要文件，使用 `log.AddHandler(log.NewFileHandler("app.log"))`

**Q: 可以在运行时改变日志级别吗？**
A: 可以，使用 `log.SetMinLevel(level)` 改变全局日志级别

**Q: 框架日志会影响性能吗？**
A: Info 级别影响很小。Debug 和 Trace 级别会有明显影响，仅在开发/调试时使用

## 参考

- 完整示例：[examples/debug_log/main.go](../examples/debug_log/main.go)
- 日志 API：[pkg/log/README.md](../pkg/log/README.md)
- 快速参考：[LOG_QUICKREF.md](../LOG_QUICKREF.md)
