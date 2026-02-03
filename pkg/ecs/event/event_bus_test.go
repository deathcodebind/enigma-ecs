//go:build ignore
// +build ignore

package event

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestEventBusBasic(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// 订阅事件
	ch := bus.Subscribe("test")

	// 发送事件
	bus.Publish("test", 42)

	// 接收事件
	select {
	case event := <-ch:
		if event != 42 {
			t.Errorf("expected 42, got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("failed to receive event")
	}
}

func TestEventBusMultipleSubscribers(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// 多个订阅者
	ch1 := bus.Subscribe("test")
	ch2 := bus.Subscribe("test")

	// 发送事件
	bus.Publish("test", "hello")

	// 两个订阅者都应该接收到
	select {
	case event := <-ch1:
		if event != "hello" {
			t.Errorf("ch1: expected 'hello', got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("ch1: failed to receive event")
	}

	select {
	case event := <-ch2:
		if event != "hello" {
			t.Errorf("ch2: expected 'hello', got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("ch2: failed to receive event")
	}
}

func TestEventBusMultipleTypes(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// 订阅不同类型的事件
	chA := bus.Subscribe("eventA")
	chB := bus.Subscribe("eventB")

	// 发送事件
	bus.Publish("eventA", 1)
	bus.Publish("eventB", 2)

	// 验证接收
	select {
	case event := <-chA:
		if event != 1 {
			t.Errorf("chA: expected 1, got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("chA: failed to receive event")
	}

	select {
	case event := <-chB:
		if event != 2 {
			t.Errorf("chB: expected 2, got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("chB: failed to receive event")
	}
}

func TestEventBusNonBlocking(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// 创建缓冲已满的channel
	ch := bus.Subscribe("test")
	// 填满缓冲区（默认缓冲为16）
	for i := 0; i < 16; i++ {
		bus.Publish("test", i)
	}

	// 再发送一个事件，应该被丢弃（非阻塞）
	bus.Publish("test", "dropped")

	// 接收前16个事件
	for i := 0; i < 16; i++ {
		select {
		case event := <-ch:
			if event != i {
				t.Errorf("expected %d, got %v", i, event)
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("failed to receive event %d", i)
		}
	}

	// channel应该没有更多数据（"dropped"被跳过）
	select {
	case <-ch:
		t.Error("should not receive 'dropped' event")
	case <-time.After(50 * time.Millisecond):
		// 正确，没有更多数据
	}
}

func TestEventBusBlocking(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	ch := bus.Subscribe("test")

	// 填满缓冲区
	for i := 0; i < 16; i++ {
		bus.Publish("test", i)
	}

	// PublishBlocking 会阻塞直到消费者读取
	done := make(chan bool)
	go func() {
		time.Sleep(50 * time.Millisecond) // 延迟后再读
		bus.PublishBlocking("test", "blocking")
		done <- true
	}()

	// 先消费所有缓冲的事件
	for i := 0; i < 16; i++ {
		<-ch
	}

	// 现在读取blocking发送的事件
	select {
	case event := <-ch:
		if event != "blocking" {
			t.Errorf("expected 'blocking', got %v", event)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("failed to receive blocking event")
	}

	<-done
}

func TestSubscriberContext(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	ctx := NewSubscriberContext(bus)

	// 订阅多个事件类型
	chA := ctx.On("eventA")
	chB := ctx.On("eventB")

	// 使用context发送事件
	ctx.Emit("eventA", "data_a")
	ctx.Emit("eventB", "data_b")

	// 验证接收
	select {
	case event := <-chA:
		if event != "data_a" {
			t.Errorf("expected 'data_a', got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("failed to receive eventA")
	}

	select {
	case event := <-chB:
		if event != "data_b" {
			t.Errorf("expected 'data_b', got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("failed to receive eventB")
	}
}

func TestSubscriberContextCaching(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	ctx := NewSubscriberContext(bus)

	// 多次订阅同一事件类型应该返回同一channel
	ch1 := ctx.On("event")
	ch2 := ctx.On("event")

	// 应该是同一个channel
	if ch1 != ch2 {
		t.Error("expected same channel for repeated subscriptions")
	}
}

func TestSubscriberContextChannels(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	ctx := NewSubscriberContext(bus)

	// 订阅多个事件
	ctx.On("eventA")
	ctx.On("eventB")
	ctx.On("eventC")

	// 获取所有channel
	channels := ctx.Channels()

	if len(channels) != 3 {
		t.Errorf("expected 3 channels, got %d", len(channels))
	}

	if _, ok := channels["eventA"]; !ok {
		t.Error("eventA not found in channels")
	}
	if _, ok := channels["eventB"]; !ok {
		t.Error("eventB not found in channels")
	}
	if _, ok := channels["eventC"]; !ok {
		t.Error("eventC not found in channels")
	}
}

func TestEventBusConcurrency(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// 并发发送和接收事件
	numSenders := 5
	numReceivers := 3
	eventsPerSender := 100

	channels := make([]<-chan any, numReceivers)
	for i := 0; i < numReceivers; i++ {
		channels[i] = bus.Subscribe("concurrent")
	}

	// 并发发送事件
	var wg sync.WaitGroup
	for i := 0; i < numSenders; i++ {
		wg.Add(1)
		go func(sender int) {
			defer wg.Done()
			for j := 0; j < eventsPerSender; j++ {
				bus.Publish("concurrent", sender*1000+j)
			}
		}(i)
	}

	// 并发接收事件
	var received int32
	for i := 0; i < numReceivers; i++ {
		go func(ch <-chan any) {
			for event := range ch {
				if event != nil {
					atomic.AddInt32(&received, 1)
				}
			}
		}(channels[i])
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond)
	bus.Close()

	// 验证接收的事件数量
	// 由于是非阻塞发送，可能有事件被丢弃
	recvCount := atomic.LoadInt32(&received)
	if recvCount <= 0 {
		t.Errorf("expected to receive some events, got %d", recvCount)
	}
}

func TestEventBusCloseReceivesClosed(t *testing.T) {
	bus := NewEventBus()

	ch := bus.Subscribe("test")

	// 关闭bus
	bus.Close()

	// 立即接收应该立即返回（channel已关闭）
	select {
	case <-ch:
		// 正确，channel已关闭
	case <-time.After(100 * time.Millisecond):
		t.Error("expected channel to be closed")
	}
}

func TestEventBusPublishAfterClose(t *testing.T) {
	bus := NewEventBus()
	bus.Close()

	// Publish after close should not panic
	bus.Publish("test", 42)
	bus.PublishBlocking("test", 42)
}
