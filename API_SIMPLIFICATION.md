# ApplicationBuilder API 简化

## 概述

本文档记录 ApplicationBuilder API 的简化改动，从四个特定方法统一为两个通用方法。

## 变更

### 旧 API（已弃用）

```go
// 四个特定的方法
.AddStartupSystem(system)        // 添加单个启动系统
.AddUpdateSystem(system)          // 添加单个更新系统
.AddStartupSystems(sys1, sys2)   // 添加多个启动系统
.AddUpdateSystems(sys1, sys2)    // 添加多个更新系统
```

### 新 API（统一）

```go
// 两个通用方法，接收 stage 名称参数
.AddSystem(stageName, system)            // 添加单个系统到指定 stage
.AddSystems(stageName, sys1, sys2, ...)  // 添加多个系统到指定 stage
```

## 迁移示例

### 启动系统

```go
// 旧写法
builder.AddStartupSystem(mySys)
builder.AddStartupSystems(sys1, sys2)

// 新写法
builder.AddSystem(StartupStageName, mySys)
builder.AddSystems(StartupStageName, sys1, sys2)
```

### 更新系统

```go
// 旧写法
builder.AddUpdateSystem(mySys)
builder.AddUpdateSystems(sys1, sys2)

// 新写法
builder.AddSystem(UpdateStageName, mySys)
builder.AddSystems(UpdateStageName, sys1, sys2)
```

### 完整示例

```go
// 旧写法
app := NewApplicationBuilder().
    AddStartupSystem(initSystem).
    AddUpdateSystem(updateSystem).
    SetTargetFPS(60).
    Build()

// 新写法
app := NewApplicationBuilder().
    AddSystem(StartupStageName, initSystem).
    AddSystem(UpdateStageName, updateSystem).
    SetTargetFPS(60).
    Build()
```

## 优点

1. **API 统一** - 单一的入口点 (AddSystem) 而非多个特定方法
2. **更灵活** - 支持自定义 stage 名称，不限于 "startup" 和 "update"
3. **更可维护** - 减少代码冗余，降低维护成本
4. **向前兼容** - 可轻松扩展到新的 stage 类型

## 实现细节

- **数据结构**：`systems map[string][]system.System` 
  - Key: stage 名称
  - Value: 该 stage 下的系统列表

- **Build() 方法**：遍历 systems map，为每个 stage 创建并注册系统
  - 支持任意 stage 名称
  - 自动处理系统顺序

- **常量定义**：
  - `StartupStageName = "startup"`
  - `UpdateStageName = "update"`

## 测试覆盖

所有 28 个测试通过，包括：
- 基本的系统添加
- 多系统注册
- 链式调用
- 只执行特定 stage
- 完整的构建和运行流程

## 迁移检查清单

- [x] 更新 ApplicationBuilder 结构体
- [x] 移除旧的四个方法
- [x] 实现新的两个通用方法
- [x] 更新 Build() 方法支持任意 stage
- [x] 更新所有 8 个测试用例
- [x] 验证编译通过
- [x] 验证所有 28 个测试通过
