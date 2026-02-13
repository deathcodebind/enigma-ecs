package render

import (
	"sync/atomic"

	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// QueueOperationEvent 表示一个 GPU 队列操作
// 使用事件系统来序列化并发的队列提交
type QueueOperationEvent struct {
	OpType QueueOpType
	Data   interface{}
}

type QueueOpType int32

const (
	QueueOpTypeWriteBuffer QueueOpType = iota
	QueueOpTypeSubmit
	QueueOpTypeGetTimestampPeriod
)

// RenderQueue 是单例资源，管理 GPU 命令队列
// 设计原则：
// 1. 使用 ECS Event Reader 来序列化并发操作
// 2. 所有队列操作都通过事件系统异步处理
// 3. 提供同步和异步两种提交方式
type RenderQueue struct {
	// 核心 wgpu 队列
	queue *wgpu.Queue

	// 初始化状态
	initialized   atomic.Bool
	createdAtTick world.Tick

	// 事件驱动的操作队列
	// 这个 channel 由 RenderQueue Worker 系统持有和消费
	operationsChan chan *QueueOperationEvent
}

// NewRenderQueue 创建一个新的渲染队列资源
func NewRenderQueue(queue *wgpu.Queue, tick world.Tick) *RenderQueue {
	rq := &RenderQueue{
		queue:          queue,
		createdAtTick:  tick,
		operationsChan: make(chan *QueueOperationEvent, 128),
	}
	rq.initialized.Store(queue != nil)
	return rq
}

// IsInitialized 检查队列是否已初始化
func (rq *RenderQueue) IsInitialized() bool {
	return rq.initialized.Load()
}

// WriteBuffer 向 GPU 缓冲区写入数据
// 这个操作会被序列化并通过事件系统处理
// 调用者可以立即返回，不会阻塞等待 GPU 完成
func (rq *RenderQueue) WriteBuffer(buffer *wgpu.Buffer, offset uint64, data []byte) error {
	if !rq.IsInitialized() {
		return ErrQueueNotInitialized
	}

	// 复制数据以避免外部修改
	dataCopy := make([]byte, len(data))
	copy(dataCopy, data)

	// 发送事件，由 Worker 系统处理
	// 使用 select 以避免 channel 阻塞
	select {
	case rq.operationsChan <- &QueueOperationEvent{
		OpType: QueueOpTypeWriteBuffer,
		Data: &WriteBufferOp{
			Buffer: buffer,
			Offset: offset,
			Data:   dataCopy,
		},
	}:
		return nil
	default:
		return RenderError("queue operations channel full")
	}
}

// Submit 提交命令缓冲区到 GPU
// 这个操作会被序列化并通过事件系统处理
func (rq *RenderQueue) Submit(commandBuffers ...*wgpu.CommandBuffer) error {
	if !rq.IsInitialized() {
		return ErrQueueNotInitialized
	}

	// 复制命令缓冲区指针
	buffersCopy := make([]*wgpu.CommandBuffer, len(commandBuffers))
	copy(buffersCopy, commandBuffers)

	select {
	case rq.operationsChan <- &QueueOperationEvent{
		OpType: QueueOpTypeSubmit,
		Data: &SubmitOp{
			CommandBuffers: buffersCopy,
		},
	}:
		return nil
	default:
		return RenderError("queue operations channel full")
	}
}

// SubmitSync 同步提交命令（直接调用，不通过事件系统）
// 仅在确保不存在并发竞争的情况下使用
func (rq *RenderQueue) SubmitSync(commandBuffers ...*wgpu.CommandBuffer) error {
	if !rq.IsInitialized() {
		return ErrQueueNotInitialized
	}
	rq.queue.Submit(commandBuffers...)
	return nil
}

// GetOperationsChannel 获取操作 channel（供 Worker 系统使用）
// 这是内部方法，不应该直接调用
func (rq *RenderQueue) GetOperationsChannel() <-chan *QueueOperationEvent {
	return rq.operationsChan
}

// ProcessOperation 处理单个队列操作
// 由 RenderQueueWorker 系统调用
func (rq *RenderQueue) ProcessOperation(event *QueueOperationEvent) {
	if !rq.IsInitialized() {
		return
	}

	switch event.OpType {
	case QueueOpTypeWriteBuffer:
		op := event.Data.(*WriteBufferOp)
		rq.queue.WriteBuffer(op.Buffer, op.Offset, op.Data)

	case QueueOpTypeSubmit:
		op := event.Data.(*SubmitOp)
		rq.queue.Submit(op.CommandBuffers...)

	}
}

// =========== 队列操作定义 ===========

type WriteBufferOp struct {
	Buffer *wgpu.Buffer
	Offset uint64
	Data   []byte
}

type SubmitOp struct {
	CommandBuffers []*wgpu.CommandBuffer
}

// =========== RenderQueueWorker 系统 ===========

// RenderQueueWorkerSystem 负责消费队列操作事件
// 这个系统应该在 RenderStage 中运行
func NewRenderQueueWorkerSystem(queue *RenderQueue) system.SystemFunc {
	return system.SystemFunc(func(commands *command.Commands) {
		if queue == nil {
			return
		}
		// 非阻塞地处理所有待处理的操作
		for {
			select {
			case event, ok := <-queue.GetOperationsChannel():
				if !ok {
					// Channel 已关闭
					return
				}
				queue.ProcessOperation(event)
			default:
				// 没有更多操作
				return
			}
		}
	})
}

// =========== 与 ECS Event Reader 的集成 ===========

// 可选：使用 ECS 的 Event Reader 作为备选方案
// 如果你更喜欢完全基于事件驱动的设计，可以这样做：

// RegisterQueueEvents 向 ECS 事件系统注册队列事件
// 这允许系统通过 ECS 事件发送队列操作
func RegisterQueueEvents(app interface{}) {
	// 注册 WriteBufferEvent
	event.RegisterEventType(WriteBufferEvent{})
	// 注册 SubmitEvent
	event.RegisterEventType(SubmitEvent{})
}

// WriteBufferEvent 可以通过 ECS 事件系统发送的写入事件
type WriteBufferEvent struct {
	Buffer *wgpu.Buffer
	Offset uint64
	Data   []byte
}

// SubmitEvent 可以通过 ECS 事件系统发送的提交事件
type SubmitEvent struct {
	CommandBuffers []*wgpu.CommandBuffer
}

// QueueEventProcessorSystem 处理来自 ECS 事件系统的队列事件
// 这提供了另一种集成方式
func NewQueueEventProcessorSystem(queue *RenderQueue) system.SystemFunc {
	return system.SystemFunc(func(commands *command.Commands) {
		// 如果使用 ECS 事件系统，可以在这里处理事件
		// 这个实现取决于你的事件系统设计
	})
}
