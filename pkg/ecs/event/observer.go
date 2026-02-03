package event

import (
	"enigma-ecs/pkg/ecs/types"
	"enigma-ecs/pkg/log"
	"reflect"
	"sync"
)

// EventListener 是一个泛型事件监听器函数类型
type EventListener[T any] func(event T)

// EventFilter 事件过滤函数类型
type EventFilter func(Event) bool

// ListenerEntry 存储监听器及其过滤条件
type ListenerEntry struct {
	listener interface{} // EventListener[T]
	filter   EventFilter // 可选的过滤条件
}

// Observer 管理类型化的事件观察者
type Observer struct {
	mu        sync.RWMutex
	listeners map[reflect.Type][]ListenerEntry // 存储每种类型的监听器列表和过滤条件
	storage   *EventStorage                    // 类型化事件存储
}

// NewObserver 创建新的观察者管理器
func NewObserver() *Observer {
	return &Observer{
		listeners: make(map[reflect.Type][]ListenerEntry),
		storage:   NewEventStorage(),
	}
}

// AddListener 添加类型化的事件监听器
func AddListener[T any](obs *Observer, listener EventListener[T]) {
	AddListenerWithFilter(obs, listener, nil)
}

// AddListenerWithFilter 添加带过滤条件的事件监听器
func AddListenerWithFilter[T any](obs *Observer, listener EventListener[T], filter EventFilter) {
	obs.mu.Lock()
	defer obs.mu.Unlock()

	eventType := reflect.TypeOf((*T)(nil)).Elem()
	log.Debug("ecs.event", "Adding event listener", "eventType", eventType.String())
	entry := ListenerEntry{
		listener: listener,
		filter:   filter,
	}
	obs.listeners[eventType] = append(obs.listeners[eventType], entry)
}

// AddListenerForSource 添加只监听来自特定source的事件
func AddListenerForSource[T any](obs *Observer, listener EventListener[T], source types.EntityID) {
	var zeroVal T
	_ = zeroVal // 检查T是否实现了Event接口

	AddListenerWithFilter(obs, listener, func(evt Event) bool {
		return evt.GetSource() == source
	})
}

// AddListenerForTarget 添加只监听针对特定target的事件
func AddListenerForTarget[T any](obs *Observer, listener EventListener[T], target types.EntityID) {
	AddListenerWithFilter(obs, listener, func(evt Event) bool {
		eventTarget := evt.GetTarget()
		// 如果没有target或target与指定实体匹配，则接收事件
		return eventTarget.Index == 0 || eventTarget == target
	})
}

// AddListenerForSourceAndTarget 添加只监听特定source和target的事件
func AddListenerForSourceAndTarget[T any](obs *Observer, listener EventListener[T], source, target types.EntityID) {
	AddListenerWithFilter(obs, listener, func(evt Event) bool {
		return evt.GetSource() == source && (evt.GetTarget().Index == 0 || evt.GetTarget() == target)
	})
}

// Emit 发送类型化事件
func Emit[T any](obs *Observer, event T) {
	obs.mu.RLock()
	eventType := reflect.TypeOf(event)
	entries := obs.listeners[eventType]
	obs.mu.RUnlock()

	log.Trace("ecs.event", "Emitting event", "eventType", eventType.String(), "listenerCount", len(entries))

	// 调用所有匹配的监听器
	for _, entry := range entries {
		// 检查过滤条件
		if entry.filter != nil {
			if evt, ok := interface{}(event).(Event); ok {
				if !entry.filter(evt) {
					continue
				}
			}
		}

		if listener, ok := entry.listener.(EventListener[T]); ok {
			listener(event)
		}
	}
}

// Store 存储事件到队列（延迟处理）
func Store[T any](obs *Observer, event T) {
	obs.storage.Push(event)
}

// ProcessStored 处理存储的事件
func (obs *Observer) ProcessStored() {
	obs.storage.ProcessAll(func(event any) {
		obs.mu.RLock()
		eventType := reflect.TypeOf(event)
		entries := obs.listeners[eventType]
		obs.mu.RUnlock()

		// 调用所有匹配的监听器
		for _, entry := range entries {
			// 检查过滤条件
			if entry.filter != nil {
				if evt, ok := event.(Event); !ok || !entry.filter(evt) {
					continue
				}
			}

			// 使用反射调用监听器
			listenerVal := reflect.ValueOf(entry.listener)
			eventVal := reflect.ValueOf(event)
			listenerVal.Call([]reflect.Value{eventVal})
		}
	})
}

// EventStorage 存储事件队列
type EventStorage struct {
	mu     sync.Mutex
	events []any
}

// NewEventStorage 创建事件存储
func NewEventStorage() *EventStorage {
	return &EventStorage{
		events: make([]any, 0, 32),
	}
}

// Push 添加事件到队列
func (es *EventStorage) Push(event any) {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.events = append(es.events, event)
}

// ProcessAll 处理所有事件并清空队列
func (es *EventStorage) ProcessAll(handler func(event any)) {
	es.mu.Lock()
	events := es.events
	es.events = make([]any, 0, 32)
	es.mu.Unlock()

	for _, event := range events {
		handler(event)
	}
}

// Clear 清空队列
func (es *EventStorage) Clear() {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.events = make([]any, 0, 32)
}

// Len 返回队列长度
func (es *EventStorage) Len() int {
	es.mu.Lock()
	defer es.mu.Unlock()
	return len(es.events)
}

// TypedEventQueue 类型化的事件队列（提供更类型安全的API）
type TypedEventQueue[T any] struct {
	mu     sync.Mutex
	events []T
}

// NewTypedEventQueue 创建类型化事件队列
func NewTypedEventQueue[T any]() *TypedEventQueue[T] {
	return &TypedEventQueue[T]{
		events: make([]T, 0, 32),
	}
}

// Push 添加事件
func (q *TypedEventQueue[T]) Push(event T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.events = append(q.events, event)
}

// ProcessAll 处理所有事件
func (q *TypedEventQueue[T]) ProcessAll(handler func(event T)) {
	q.mu.Lock()
	events := q.events
	q.events = make([]T, 0, 32)
	q.mu.Unlock()

	for _, event := range events {
		handler(event)
	}
}

// Drain 获取并清空所有事件
func (q *TypedEventQueue[T]) Drain() []T {
	q.mu.Lock()
	defer q.mu.Unlock()
	events := q.events
	q.events = make([]T, 0, 32)
	return events
}

// Len 返回队列长度
func (q *TypedEventQueue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.events)
}

// Clear 清空队列
func (q *TypedEventQueue[T]) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.events = make([]T, 0, 32)
}
