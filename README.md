# Enigma ECS

> **⚠️ 项目已归档 (ARCHIVED)** - 2026年2月5日
> 
> 本项目因Go module系统限制导致架构重构困难而归档。详见 [ARCHIVED.md](./ARCHIVED.md)  
> **可复用模块**: `pkg/log` 将被独立提取为单独的Go module

一个高性能、类型安全的 Go ECS (Entity Component System) 框架。

> **当前版本：v0.2.1-dev** (开发中)  
> 稳定版本：[v0.2.0](https://github.com/yourusername/enigma-ecs/tree/v0.2.0)

## 特性

### ECS 核心
- ✅ **完整的 ECS 架构**：Entity、Component、System、World
- ✅ **灵活的系统类型**：支持无参数、Commands-only、Query-only、Commands+Query 四种系统
- ✅ **类型安全**：泛型组件注册和查询
- ✅ **并行执行**：自动批次化系统并行执行
- ✅ **事件系统**：Observer 模式的事件处理
- ✅ **命令缓冲**：延迟执行的实体/组件操作
- ✅ **链式 API**：Fluent 风格的 EntityCommand API

### 调试工具
- ✅ **内置调试日志**：一行代码启用框架级调试日志
- ✅ **Tracing 风格日志**：层级缩进、包订阅、多级别过滤
- ✅ **零配置**：自动配置所有 ECS 框架包的日志

## 快速开始

```go
package main

import (
    "enigma-ecs/pkg/ecs"
    "enigma-ecs/pkg/ecs/command"
    "enigma-ecs/pkg/ecs/store"
    "enigma-ecs/pkg/ecs/system"
    "enigma-ecs/pkg/log"
)

type Position struct { X, Y float64 }
type Velocity struct { VX, VY float64 }

func main() {
    // 创建应用并启用调试日志（可选）
    builder := ecs.NewApplicationBuilder().
        EnableDebugLog(log.LevelInfo). // 一行代码启用调试！
        SetTargetFPS(60)

    app := builder.GetApplication()

    // 注册组件
    store.Register[Position]()
    store.Register[Velocity]()

    // Startup system: 创建实体
    startup := system.SystemFunc(func(cmd *command.Commands) {
        entity := cmd.Spawn()
        ec := cmd.WithEntity(entity)
        command.AddComponent(ec, Position{X: 0, Y: 0})
        command.AddComponent(ec, Velocity{VX: 1, VY: 1})
    })

    // Update system: 更新位置
    update := system.SystemFuncQuery(func(query *system.QueryContext) {
        results := query.NewQuery().
            With(store.ComponentID[Position]()).
            With(store.ComponentID[Velocity]()).
            Build()

        for _, entity := range results {
            pos := query.Get[Position](entity)
            vel := query.Get[Velocity](entity)
            if pos != nil && vel != nil {
                newPos := *pos
                newPos.X += vel.VX
                newPos.Y += vel.VY
                query.Modifier().SetComponent(entity, newPos)
            }
        }
    })

    builder.AddSystem("startup", startup)
    builder.AddSystem("update", update)
    builder.Run()
}
```

## 项目结构

```
enigma-ecs/
├── pkg/
│   ├── ecs/              # ECS 核心
│   │   ├── command/      # 命令系统
│   │   ├── component/    # 组件定义
│   │   ├── dispatcher/   # 系统调度器
│   │   ├── event/        # 事件系统
│   │   ├── query/        # 实体查询
│   │   ├── resource/     # 全局资源
│   │   ├── store/        # 组件存储
│   │   ├── system/       # 系统定义
│   │   └── world/        # 世界管理
│   ├── log/              # 日志系统
│   └── graphics/         # 图形渲染（规划中）
└── examples/             # 示例程序
```

## 文档

- 📖 [调试日志指南](DEBUG_LOG_GUIDE.md) - 如何使用内置调试日志
- 📚 [日志 API 文档](pkg/log/README.md) - 日志系统详细文档
- 🚀 [日志快速参考](LOG_QUICKREF.md) - 日志使用速查表
- 📝 [日志集成说明](LOGGING.md) - 框架日志集成详情
- 📊 [基准测试](BENCHMARKS.md) - 最新基准测试结果

## 示例

- [circle_motion](examples/circle_motion/main.go) - 圆周运动示例
- [debug_log](examples/debug_log/main.go) - 调试日志演示
- [log_demo](examples/log_demo/main.go) - 多级别日志演示
- [logging](examples/logging/main.go) - 日志包功能演示

## 测试

```bash
# 运行所有测试
go test ./pkg/...

# 运行特定包测试
go test ./pkg/ecs
go test ./pkg/log

# 查看测试覆盖率
go test -cover ./pkg/...
```

所有测试通过：✅ 33 个测试用例

## 基准测试

运行命令：

```
go test ./pkg/ecs -bench . -run ^$ -count=1 -benchtime=200ms
```

结果（macOS / Apple M2）：

```
BenchmarkSpawnEntity-8             10000            201800 ns/op
BenchmarkAddComponents-8             456           1080212 ns/op
BenchmarkGetComponent-8          6307483                37.21 ns/op
```

## 依赖

- Go 1.25.1+

## 依赖

- Go 1.25.1+

## 版本历史

### v0.2.0 (2026-02-04) - 渲染与窗口系统

**新增与修复：**
- ✅ 有序插件系统与预注册资源
- ✅ Startup 串行执行（主线程）
- ✅ 窗口资源强引用，避免 GC 释放
- ✅ RenderDevice/RenderSurface 初始化稳定
- ✅ 相机提取与渲染流程跑通
- ✅ 渲染主循环事件轮询

**基准测试：**
- ✅ 添加 ECS 基准测试（实体创建、组件读写）

### v0.1.0 (2026-02-02) - ECS 核心 + 调试日志

**核心特性：**
- ✅ 完整的 ECS 架构实现（Entity、Component、System、World）
- ✅ 四种灵活的系统类型（无参数、Commands-only、Query-only、Commands+Query）
- ✅ 类型安全的组件系统
- ✅ 并行系统执行与批次化
- ✅ 事件系统（Observer 模式）
- ✅ 命令缓冲系统
- ✅ EntityCommand 链式 API

**调试工具：**
- ✅ 内置 tracing 风格日志系统
- ✅ 一行代码启用框架调试：`EnableDebugLog(level)`
- ✅ 多级别日志过滤（Trace、Debug、Info）
- ✅ 包订阅机制
- ✅ 层级缩进显示

**测试：**
- ✅ 33 个测试用例全部通过
- ✅ 核心功能完整覆盖

## 路线图

### v0.2.0 - 图形渲染系统（开发中）
- [ ] WebGPU/WGPU CGO 绑定
- [ ] 窗口管理系统
- [ ] 渲染管理器
- [ ] 基础图形 API
- [ ] 图形资源管理
- [ ] 着色器系统

### 未来版本
- [ ] 输入系统
- [ ] 物理系统
- [ ] 音频系统
- [ ] 资源管理系统

## 许可证

MIT
