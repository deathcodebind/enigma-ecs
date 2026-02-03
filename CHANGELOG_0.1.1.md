# Version 0.1.1

Release Date: 2026-02-03

## 主要改进

### 🚀 性能优化

#### 对象池系统
- **Commands 对象池**: 性能提升 ~33% (271ns vs 407ns)
- **Query 对象池**: 预分配优化，减少 GC 压力
- **EventStorage 优化**: 避免频繁切片分配

#### 内存优化
- **SparseSet 预分配**: 默认容量 64，支持自定义容量
- **智能容量管理**: 自动释放过大缓冲（>1024）

### 🔒 并发安全改进

#### 细粒度锁
- **ApplicationBuilder**: 拆分为 systemsMu 和 configMu (RWMutex)
- **ComponentRegistry**: 拆分为 typeMapMu 和 tagMu (RWMutex)
- **读多写少场景**: 使用 RWMutex 提升并发读性能

### 📋 架构标准化

#### 分层并发策略
- **底层数据层**: Lock-Free + Tick + 避免 GC
- **中层协调层**: Tick + 细粒度锁混合
- **上层应用层**: 细粒度锁

#### Tick 使用规范
- 明确定义必须/可选/不需要使用 Tick 的场景
- 统一 GC 优化标准

### 🎯 新增功能

#### Time 资源系统
- **内置 Time 资源**: 自动更新和管理
- **DeltaTime**: 帧间隔时间
- **ElapsedTime**: 累计游戏时间
- **FrameCount**: 总帧数

#### Resource CRUD
- 完整的资源管理 API
- 类型安全的资源访问
- 自动注册和生命周期管理

### 📊 性能指标

| 操作 | 优化前 | 优化后 | 提升 |
|------|-------|-------|------|
| Commands 创建 | 407.3 ns/op | 271.1 ns/op | 33% ⬆️ |
| 内存分配 | 频繁 GC | 对象池复用 | ~30MB/1M次 ⬇️ |

### 🐛 Bug 修复

- 修复 Observer 事件存储冲突问题（分离 namedStorage）
- 修复 EntityID Generation 字段未正确使用的问题
- 修复 AppExit 事件优先级问题（移到帧开始处理）

### 📚 文档完善

- 新增 `CONCURRENCY_STRATEGY.md` - 并发安全策略
- 新增 `OPTIMIZATION_COMPLETE.md` - 优化实施总结
- 完善 API 使用指南和最佳实践

## 兼容性

- ✅ 向后兼容 0.1.0
- ✅ 现有 API 保持稳定
- ✅ 新增 API 为可选使用

## 下一步

0.1.2 版本计划：
- 插件系统设计
- 图形化支持扩展点
- 应用扩展机制
