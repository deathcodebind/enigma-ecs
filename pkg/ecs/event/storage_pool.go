package event

import (
	"sync"
)

// eventSlicePool 是事件切片的对象池，避免频繁分配
var eventSlicePool = sync.Pool{
	New: func() interface{} {
		slice := make([]any, 0, 64) // 预分配64个事件容量
		return &slice
	},
}

// acquireEventSlice 从池中获取事件切片
func acquireEventSlice() *[]any {
	slice := eventSlicePool.Get().(*[]any)
	*slice = (*slice)[:0] // 重置切片但保留底层数组
	return slice
}

// releaseEventSlice 将事件切片归还到池中
func releaseEventSlice(slice *[]any) {
	if slice == nil {
		return
	}
	
	// 如果容量过大，不放回池中，让 GC 回收
	if cap(*slice) > 512 {
		return
	}
	
	// 清理引用，避免内存泄漏
	for i := range *slice {
		(*slice)[i] = nil
	}
	*slice = (*slice)[:0]
	
	eventSlicePool.Put(slice)
}

// OptimizedEventStorage 优化的事件存储，减少 GC 压力
type OptimizedEventStorage struct {
	mu       sync.Mutex
	events   *[]any // 使用指针以便池化
	capacity int    // 初始容量
}

// NewOptimizedEventStorage 创建优化的事件存储
func NewOptimizedEventStorage(capacity int) *OptimizedEventStorage {
	if capacity <= 0 {
		capacity = 64
	}
	return &OptimizedEventStorage{
		events:   acquireEventSlice(),
		capacity: capacity,
	}
}

// Push 添加事件到队列
func (es *OptimizedEventStorage) Push(event any) {
	es.mu.Lock()
	defer es.mu.Unlock()
	*es.events = append(*es.events, event)
}

// ProcessAll 处理所有事件并清空队列
func (es *OptimizedEventStorage) ProcessAll(handler func(event any)) {
	es.mu.Lock()
	// 交换切片，允许在处理时继续接收新事件
	oldEvents := es.events
	es.events = acquireEventSlice()
	es.mu.Unlock()

	// 处理事件
	for _, event := range *oldEvents {
		handler(event)
	}
	
	// 归还切片到池中
	releaseEventSlice(oldEvents)
}

// ProcessAllSync 同步处理所有事件（持有锁期间不接收新事件）
func (es *OptimizedEventStorage) ProcessAllSync(handler func(event any)) {
	es.mu.Lock()
	defer es.mu.Unlock()
	
	for _, event := range *es.events {
		handler(event)
	}
	
	// 清空但保留底层数组
	*es.events = (*es.events)[:0]
}

// Clear 清空队列
func (es *OptimizedEventStorage) Clear() {
	es.mu.Lock()
	defer es.mu.Unlock()
	
	// 清理引用
	for i := range *es.events {
		(*es.events)[i] = nil
	}
	*es.events = (*es.events)[:0]
}

// Len 返回队列长度
func (es *OptimizedEventStorage) Len() int {
	es.mu.Lock()
	defer es.mu.Unlock()
	return len(*es.events)
}

// Release 释放资源（在不再使用时调用）
func (es *OptimizedEventStorage) Release() {
	es.mu.Lock()
	defer es.mu.Unlock()
	
	if es.events != nil {
		releaseEventSlice(es.events)
		es.events = nil
	}
}

// typedEventSlicePool 是类型化事件切片的池工厂
type typedEventSlicePool[T any] struct {
	pool sync.Pool
}

func newTypedEventSlicePool[T any](capacity int) *typedEventSlicePool[T] {
	return &typedEventSlicePool[T]{
		pool: sync.Pool{
			New: func() interface{} {
				slice := make([]T, 0, capacity)
				return &slice
			},
		},
	}
}

func (p *typedEventSlicePool[T]) acquire() *[]T {
	slice := p.pool.Get().(*[]T)
	*slice = (*slice)[:0]
	return slice
}

func (p *typedEventSlicePool[T]) release(slice *[]T) {
	if slice == nil {
		return
	}
	
	// 如果容量过大，不放回池中
	if cap(*slice) > 512 {
		return
	}
	
	// 清理切片
	*slice = (*slice)[:0]
	p.pool.Put(slice)
}

// OptimizedTypedEventQueue 优化的类型化事件队列
type OptimizedTypedEventQueue[T any] struct {
	mu     sync.Mutex
	events *[]T
	pool   *typedEventSlicePool[T]
}

// NewOptimizedTypedEventQueue 创建优化的类型化事件队列
func NewOptimizedTypedEventQueue[T any](capacity int) *OptimizedTypedEventQueue[T] {
	if capacity <= 0 {
		capacity = 64
	}
	pool := newTypedEventSlicePool[T](capacity)
	return &OptimizedTypedEventQueue[T]{
		events: pool.acquire(),
		pool:   pool,
	}
}

// Push 添加事件
func (q *OptimizedTypedEventQueue[T]) Push(event T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	*q.events = append(*q.events, event)
}

// ProcessAll 处理所有事件并清空队列
func (q *OptimizedTypedEventQueue[T]) ProcessAll(handler func(event T)) {
	q.mu.Lock()
	oldEvents := q.events
	q.events = q.pool.acquire()
	q.mu.Unlock()

	for _, event := range *oldEvents {
		handler(event)
	}
	
	q.pool.release(oldEvents)
}

// Len 返回队列长度
func (q *OptimizedTypedEventQueue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(*q.events)
}

// Release 释放资源
func (q *OptimizedTypedEventQueue[T]) Release() {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	if q.events != nil {
		q.pool.release(q.events)
		q.events = nil
	}
}
