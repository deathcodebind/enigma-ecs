# Dispatcher 设计记录（阶段性）

本文档记录当前阶段对 Dispatcher 的所有设计决策，作为后续实现的依据。

## 1. 总体目标

- 以并行为核心，优先利用 Go 的 goroutine 与 channel。
- 支持多 Stage 调度，Stage 内系统尽可能并行。
- 允许配置系统执行顺序与依赖关系。
- 在并行执行前进行冲突检测，冲突则阻止运行。

## 2. Stage 与并行执行

- Dispatcher 由多个 Stage 组成，Stage 按顺序执行。
- 每个 Stage 内包含多个系统，系统尽可能并行。
- 允许对系统设置执行顺序（依赖关系）。

## 3. 查询与 Archetype

- Dispatcher 根据系统提供的 Query Condition 查询符合条件的 Archetype。
- 通过合并查询结果得到系统实际可操作的 Archetype 集合。

## 3.1 Archetype 设计补充

- Archetype 的本质是一组组件 ID。
- Archetype Table 以组件 ID 集合作为表头，存储该 Archetype 下的实体 ID。
- 当实体的 Archetype 发生变化时，需要在两个 Archetype Table 之间迁移该实体。

## 4. 并行冲突检测规则

- 对同一 Stage 内并行系统进行两两检测：
  - 计算两系统查询结果的交集（AND）。
  - 如果交集为空，可并行执行。
  - 如果交集不为空：
    - 两系统对冲突数据均为只读，可并行。
    - 任一系统存在写入，判定冲突，阻止运行。

## 5. 延迟写入与 Command

- 系统执行时对“修改”统一视为 Command。
- Command 可以：
  - 单次提交（即时执行）。
  - 按上下文批量提交（例如系统结束、Stage 结束）。
- 系统只生成 Command，不直接写入真实数据。

## 6. Resource（全局单例数据）

- 除组件外，需要全局单例的 Resource 作为共享状态。
- Resource 可被 Query，但默认只读。
- 系统内禁止直接修改 Resource。
- 若需要修改，必须通过 Command 重新插入同类型 Resource，变更在下一帧生效。
- 多系统修改同一 Resource 会产生冲突，处理方式参考 Bevy 的思路。

## 7. 系统执行条件与全局状态

- 某些系统只在满足某些条件时执行。
- 该条件是全局状态而非组件，因此应由 Resource 或事件驱动。

## 8. 事件系统（两种并存）

- 需要同时支持两类事件系统：

### 8.1 Channel 事件系统

- 基于 channel 发送事件。
- Dispatcher 每帧轮询 channel，确认是否收到消息。

### 8.2 Observer 事件系统

- 观察者模式，订阅/发布事件。
- 可用于即时响应或由 Dispatcher 控制触发。

## 9. 重要约束

- 系统内禁止直接修改 Resource。
- 并行系统若在 Query 结果上有交集且存在写入，必须阻止运行。
- Command 模式是延迟写入的唯一入口。

## 10. 待扩展模块

- Archetype 结构与管理
- Query Condition 设计
- 并行冲突检测实现
- Command Buffer 与提交策略
- Resource 存储与访问层
- 事件系统的统一抽象与调度

## 11. 组件注册（设计补充）

- 由于 Go 缺少类似 Rust 的 derive 宏，且基于接口的组件会带来大量样板代码，因此需要显式注册组件类型。
- 注册过程需要：
  - 读取组件类型信息（反射或其他方式）。
  - 生成组件 ID。
  - 视需要创建对应的 Archetype Table。

### 11.1 组件 ID 分配策略

- 两种可选策略：
  - 类型名 Hash
  - 唯一 ID 生成器
- 选择更可靠的方案作为默认策略。

## 12. 实体 ID 设计补充

- 实体 ID 由两个 32 位整数组成：
  - Index
  - Generation

## 13. ECS World 设计补充

- World 负责存储所有组件数据。
- 每种组件采用线性存储（数组或其他线性结构）。
- 使用 Sparse Set 将实体 ID 与组件存储索引关联，以便快速查询。
- Sparse Set 与组件存储需要线程安全保证，方案可参考 Bevy 的实现思路。
- World 还需要维护 Archetype Table 等结构。

## 14. 项目结构（基础版）

- cmd/
- pkg/
  - ecs/
    - dispatcher/
    - archetype/
    - world/
    - component/
    - resource/
    - event/
    - command/
    - query/（暂缓实现）
  - graphics/（WGPU 预留）
- docs/dispatcher.md
