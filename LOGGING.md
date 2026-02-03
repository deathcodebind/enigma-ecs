# ECS 日志集成总结

## 已添加的日志记录

### 1. Application Builder (`pkg/ecs/application_builder.go`)

**日志级别：Debug & Info**

- `Build()`: 应用构建时记录 stage 注册信息
  - Debug: 每个 stage 的系统数量
  - Info: 构建完成，总 stage 数量

- `Run()`: 应用运行生命周期
  - Info: 应用启动
  - Info: 运行 startup stage
  - Info: 进入主循环（包含目标FPS）
  - Trace: 每帧运行 update stage
  - Info: 收到退出信号并关闭

**订阅包名**: `ecs.app`, `ecs.builder`

### 2. Dispatcher (`pkg/ecs/dispatcher/manager_core.go`)

**日志级别：Trace**

- `executeEntries()`: 系统执行跟踪
  - Trace: 执行系统条目（包含条目数量）
  - Trace: 执行批次（批次索引和系统数量）
  - Scope: 使用 `BeginScope` 提供层级缩进

**订阅包名**: `ecs.dispatcher`

### 3. Commands (`pkg/ecs/command/commands_core.go`)

**日志级别：Debug & Trace**

- `Spawn()`: 实体创建
  - Debug: 队列生成命令（包含 entityID）

- `DespawnEntity()`: 实体销毁
  - Debug: 队列销毁命令（包含 entityID）

- `AddComponent()`: 组件添加
  - Trace: 队列添加组件命令（包含 entityID 和 componentID）

**订阅包名**: `ecs.commands`

### 4. Event System (`pkg/ecs/event/observer.go`)

**日志级别：Debug & Trace**

- `AddListenerWithFilter()`: 监听器注册
  - Debug: 添加事件监听器（包含事件类型）

- `Emit()`: 事件发射
  - Trace: 发射事件（包含事件类型和监听器数量）

**订阅包名**: `ecs.event`

## 日志级别使用指南

### Trace (最详细)
用于调试系统执行流程：
- 每帧的系统执行
- 每个批次的执行
- 组件操作的详细信息
- 事件发射的详细信息

**使用场景**: 深度调试、性能分析、理解执行流程

### Debug (开发级别)
用于开发时的信息：
- 应用构建过程
- 实体创建/销毁
- 监听器注册
- Stage 注册

**使用场景**: 开发过程、集成测试、故障排查

### Info (生产级别)
用于生产环境的重要事件：
- 应用启动/关闭
- 主循环状态
- 构建完成

**使用场景**: 生产日志、应用监控、关键事件追踪

## 示例配置

### 基础配置（生产环境）

```go
import "enigma-ecs/pkg/log"

// 只输出 Info 及以上级别
log.AddHandler(log.NewStdoutHandler())
log.SetMinLevel(log.LevelInfo)

// 订阅关键包
log.Subscribe("ecs.app")
```

### 开发配置

```go
// 输出 Debug 及以上级别
log.AddHandler(log.NewStdoutHandler())
log.SetMinLevel(log.LevelDebug)

// 订阅所有 ECS 包
log.Subscribe("ecs.app")
log.Subscribe("ecs.builder")
log.Subscribe("ecs.commands")
log.Subscribe("ecs.dispatcher")
log.Subscribe("ecs.event")
```

### 深度调试配置

```go
// 输出所有级别（包括 Trace）
log.AddHandler(log.NewStdoutHandler())
log.SetMinLevel(log.LevelTrace)

// 订阅所有包（留空表示全部）
log.Subscribe("")
```

## 示例

### examples/log_demo/main.go

演示三种日志级别的输出效果：
1. Info 级别：只显示应用生命周期事件
2. Debug 级别：包含构建过程和命令队列
3. Trace 级别：包含完整的系统执行流程

运行示例：
```bash
go run ./examples/log_demo/main.go
```

### examples/circle_motion/main.go

已更新为包含日志配置的实际应用示例。

## 输出示例

### Info 级别
```
14:43:08.129  [ecs.app] INFO: Starting application
14:43:08.129  [ecs.builder] INFO: Application built successfully
      stageCount: 2
14:43:08.129  [ecs.app] INFO: Running startup stage
14:43:08.129  [ecs.app] INFO: Entering main loop
      targetFPS: 100
14:43:08.160  [ecs.app] INFO: Received exit signal, shutting down
```

### Debug 级别
```
14:43:08.261  [ecs.builder] DEBUG: Building application
14:43:08.261  [ecs.builder] DEBUG: Registering stage
      stage: startup
      systemCount: 1
14:43:08.261    [ecs.commands] DEBUG: Queuing spawn command
        entityID: {0 1}
```

### Trace 级别
```
14:43:08.394  [ecs.dispatcher] TRACE: Executing system entries
      count: 1
14:43:08.394    [ecs.dispatcher] TRACE: Executing batch
        batchIndex: 0
        systemCount: 1
14:43:08.394    [ecs.commands] TRACE: Queuing add component
        entityID: {0 1}
        componentID: 1
```

## 测试状态

所有测试通过：
- ✅ pkg/ecs: 28 tests
- ✅ pkg/log: 5 tests
- ✅ 所有子包测试通过

日志添加未破坏任何现有功能。
