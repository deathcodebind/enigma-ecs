# 日志快速参考

## 快速开始

```go
import "enigma-ecs/pkg/log"

// 1. 添加处理器（必需）
log.AddHandler(log.NewStdoutHandler())

// 2. 设置最低级别（可选，默认 Info）
log.SetMinLevel(log.LevelInfo)  // Info, Warn, Error, Fatal
// log.SetMinLevel(log.LevelDebug)  // Debug + 以上
// log.SetMinLevel(log.LevelTrace)  // 所有日志

// 3. 订阅包（可选，默认全部）
log.Subscribe("ecs.app")
log.Subscribe("ecs.builder")
log.Subscribe("myapp")
```

## ECS 框架日志包

| 包名 | 内容 | 推荐级别 |
|------|------|----------|
| `ecs.app` | 应用启动、主循环、退出 | Info |
| `ecs.builder` | 应用构建、stage 注册 | Debug |
| `ecs.dispatcher` | 系统执行、批次处理 | Trace |
| `ecs.commands` | 实体/组件操作队列 | Debug/Trace |
| `ecs.event` | 事件监听器、发射 | Debug/Trace |

## 日志级别

| 级别 | 用途 | 示例 |
|------|------|------|
| **Trace** | 最详细，每帧操作 | 系统批次执行、组件添加 |
| **Debug** | 开发调试 | 实体创建、监听器注册 |
| **Info** | 生产重要事件 | 应用启动、关闭 |
| **Warn** | 警告 | 资源不足 |
| **Error** | 错误 | 操作失败 |
| **Fatal** | 致命错误 | 应用崩溃 |

## 常用配置场景

### 生产环境（最少日志）
```go
log.AddHandler(log.NewStdoutHandler())
log.SetMinLevel(log.LevelInfo)
log.Subscribe("ecs.app")
```

### 开发环境（标准调试）
```go
log.AddHandler(log.NewStdoutHandler())
log.SetMinLevel(log.LevelDebug)
log.Subscribe("ecs.app")
log.Subscribe("ecs.builder")
log.Subscribe("ecs.commands")
```

### 性能分析（完整跟踪）
```go
log.AddHandler(log.NewStdoutHandler())
log.SetMinLevel(log.LevelTrace)
// 订阅所有包
log.Subscribe("")
```

### 保存到文件
```go
fileHandler, _ := log.NewFileHandler("app.log")
log.AddHandler(fileHandler)
```

## 在你的代码中使用

```go
// 记录应用事件
log.Info("myapp", "User logged in", "userId", 123)

// 使用 scope 进行层级跟踪
defer log.BeginScope("myapp")()
log.Debug("myapp", "Processing request")
// 内部日志会自动缩进

// 多个属性
log.Warn("myapp", "Cache miss", 
    "key", "user:123", 
    "attempts", 3,
    "latency", "50ms")
```

## 输出格式

```
时间戳     缩进 [包名] 级别: 消息
14:43:08.129  [ecs.app] INFO: Starting application
14:43:08.129    [ecs.builder] DEBUG: Registering stage
                  属性: 值
      stage: startup
      systemCount: 1
```

## 性能建议

1. **生产环境使用 Info 级别**：避免大量 Trace/Debug 日志影响性能
2. **选择性订阅**：只订阅需要的包，减少日志处理开销
3. **使用文件处理器**：高频日志使用文件而非 stdout
4. **条件记录**：在高频路径中使用 if 检查级别
