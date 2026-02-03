# ECS 并发安全与性能优化策略

## 分层策略

### 底层数据层（Lock-Free + Tick）
**组件**: SparseSet, ArchetypeStorage, Storage, resource.Store

**策略**:
- ✅ 使用 `atomic.Pointer` 进行结构替换（Copy-on-Write）
- ✅ 使用 `atomic.Uint64` 追踪 changeTick
- ✅ 所有修改操作必须携带 Tick 参数
- ✅ 避免 GC：使用预分配、对象池、栈分配

**原因**: 
- 高频访问路径，性能关键
- 多个系统可能并发读取
- Tick 保证数据一致性，GC 可能影响 Tick 的可靠性

### 中层协调层（Tick + 细粒度锁）
**组件**: event.Observer, event.EventBus, Dispatcher, SystemManager

**策略**:
- ✅ 结构修改用细粒度锁（如 AddSystem, Observe）
- ✅ 执行状态用 Tick（如 currentTick）
- ✅ 读多写少的用 RWMutex
- 🔄 可以接受适度 GC

**原因**:
- 需要协调多个底层组件
- 部分操作需要原子性（如添加 observer）
- 执行期间需要 Tick 同步

### 上层应用层（细粒度锁）
**组件**: Application, ApplicationBuilder, Registry

**策略**:
- ✅ 将粗粒度锁拆分为多个细粒度锁
- ✅ 每个独立的数据结构使用独立的锁
- ❌ 不需要 Tick（偶尔访问）
- ✅ 可以接受 GC

**原因**:
- 低频操作（初始化、配置）
- 不涉及高频数据访问
- 灵活性比性能更重要

## 对象池策略

### Commands 对象池
```go
var commandsPool = sync.Pool{
    New: func() interface{} {
        return &Commands{
            commands: make([]Command, 0, 64),
        }
    },
}
```

**回收时机**: 每帧执行完毕后

### Query 对象池
```go
var queryResultPool = sync.Pool{
    New: func() interface{} {
        return &QueryResult{
            entities: make([]EntityID, 0, 128),
        }
    },
}
```

**回收时机**: Query 完成后立即回收

## GC 优化指南

### 必须避免 GC
- SparseSet 的 sparse/dense 数组
- Storage 的 columns 映射
- Commands 的 commands 切片
- EventStorage 的 events 切片

### 优化技术
1. **预分配**: 创建时指定容量
2. **对象池**: 复用频繁分配的对象
3. **栈分配**: 小对象使用数组而非切片
4. **Copy-on-Write**: atomic.Pointer 配合不可变数据

## Tick 使用规范

### 必须使用 Tick
- ✅ 所有数据修改操作（Add/Remove/Set）
- ✅ 版本追踪（changeTick）
- ✅ 一致性检查

### 可选使用 Tick
- 🔄 Debug 信息
- 🔄 性能统计

### 不使用 Tick
- ❌ 只读查询（Get/Has）
- ❌ 结构性配置（AddSystem/AddStage）

## 实施优先级

### P0 - 高优先级（性能关键路径）
1. ✅ Commands 对象池
2. ✅ Query 对象池
3. ✅ EventStorage 避免 GC

### P1 - 中优先级（优化体验）
4. ✅ ApplicationBuilder 细粒度锁
5. ✅ Registry 细粒度锁
6. ✅ Observer 优化

### P2 - 低优先级（长期优化）
7. 🔄 SparseSet 预分配优化
8. 🔄 性能监控和 profiling
