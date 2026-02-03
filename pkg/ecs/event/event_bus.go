//go:build ignore
// +build ignore

package event

import "sync"

// EventBus 提供基于channel的事件派发机制
// 系统可以订阅特定类型的事件，通过channel接收事件
type EventBus struct {
	mu       sync.RWMutex
	channels map[string][]chan any
	closed   bool
}

// NewEventBus 创建新的事件总线
func NewEventBus() *EventBus {
	return &EventBus{
		channels: make(map[string][]chan any),
	}
}

// Subscribe 订阅指定类型的事件，返回只读channel
// 每次订阅返回新的channel，允许多个订阅者独立接收同一类型的事件
func (eb *EventBus) Subscribe(eventType string) <-chan any {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	if eb.closed {
		// 返回一个已关闭的channel
		ch := make(chan any)
		close(ch)
		return ch
	}

	// 创建缓冲channel，允许发送者不被阻塞
	ch := make(chan any, 16)
	eb.channels[eventType] = append(eb.channels[eventType], ch)
	return ch
}

// Publish 发送事件到指定类型的所有订阅者
// 非阻塞发送：如果channel已满则跳过（不影响其他订阅者）
func (eb *EventBus) Publish(eventType string, event any) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()

	if eb.closed {
		return
	}

	channels, ok := eb.channels[eventType]
	if !ok || len(channels) == 0 {
		return
	}

	// 向所有订阅者发送事件（非阻塞）
	for _, ch := range channels {
		select {
		case ch <- event:
		default:
			// channel满了，跳过该订阅者（防止阻塞）
		}
	}
}

// PublishBlocking 同步发送事件，阻塞直到所有订阅者都接收到
// 如果任何channel已满，会一直等待
func (eb *EventBus) PublishBlocking(eventType string, event any) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()

	if eb.closed {
		return
	}

	channels, ok := eb.channels[eventType]
	if !ok || len(channels) == 0 {
		return
	}

	for _, ch := range channels {
		ch <- event
	}
}

// Close 关闭所有事件channel
func (eb *EventBus) Close() {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	if eb.closed {
		return
	}

	eb.closed = true
	for _, channels := range eb.channels {
		for _, ch := range channels {
			close(ch)
		}
	}
	eb.channels = make(map[string][]chan any)
}

// SubscriberContext 为系统提供事件订阅的上下文
// 系统可以在此注册所需的事件类型
type SubscriberContext struct {
	bus        *EventBus
	subscribed map[string]<-chan any
	mu         sync.Mutex
}

// NewSubscriberContext 创建订阅者上下文
func NewSubscriberContext(bus *EventBus) *SubscriberContext {
	return &SubscriberContext{
		bus:        bus,
		subscribed: make(map[string]<-chan any),
	}
}

// On 订阅事件类型，返回事件channel
func (sc *SubscriberContext) On(eventType string) <-chan any {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	// 如果已订阅过，返回缓存的channel
	if ch, ok := sc.subscribed[eventType]; ok {
		return ch
	}

	// 新订阅
	ch := sc.bus.Subscribe(eventType)
	sc.subscribed[eventType] = ch
	return ch
}

// Emit 发送事件（通过bus）
func (sc *SubscriberContext) Emit(eventType string, event any) {
	sc.bus.Publish(eventType, event)
}

// EmitBlocking 阻塞式发送事件
func (sc *SubscriberContext) EmitBlocking(eventType string, event any) {
	sc.bus.PublishBlocking(eventType, event)
}

// Channels 返回所有已订阅的channel（用于select）
// 返回map[eventType]channel，方便系统在select中使用
func (sc *SubscriberContext) Channels() map[string]<-chan any {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	result := make(map[string]<-chan any, len(sc.subscribed))
	for k, v := range sc.subscribed {
		result[k] = v
	}
	return result
}
