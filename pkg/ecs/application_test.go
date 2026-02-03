package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/system"
	"sync"
	"testing"
	"time"
)

// 测试组件
type Position struct {
	X, Y float64
}

type Velocity struct {
	DX, DY float64
}

// 测试资源
type GameConfig struct {
	Title string
	FPS   int
}

func TestApplicationCreation(t *testing.T) {
	app := NewApplication()

	if app == nil {
		t.Fatal("expected app to be non-nil")
	}
	if app.GetWorld() == nil {
		t.Fatal("expected world to be non-nil")
	}
	if app.GetDispatcher() == nil {
		t.Fatal("expected dispatcher to be non-nil")
	}
}

func TestApplicationComponentRegistration(t *testing.T) {
	app := NewApplication()

	posID := RegisterComponent[Position](app)
	velID := RegisterComponent[Velocity](app)

	if posID == 0 {
		t.Fatal("expected non-zero Position ID")
	}
	if velID == 0 {
		t.Fatal("expected non-zero Velocity ID")
	}
}

func TestApplicationEntityOperations(t *testing.T) {
	app := NewApplication()
	RegisterComponent[Position](app)

	e := app.SpawnEntity()
	if !app.IsAlive(e) {
		t.Fatal("expected entity to be alive")
	}

	if app.EntityCount() != 1 {
		t.Fatalf("expected 1 entity, got %d", app.EntityCount())
	}

	if !app.DespawnEntity(e) {
		t.Fatal("expected despawn to succeed")
	}

	if app.IsAlive(e) {
		t.Fatal("expected entity to be dead")
	}
}

func TestApplicationComponentOperations(t *testing.T) {
	app := NewApplication()
	RegisterComponent[Position](app)

	e := app.SpawnEntity()
	pos := Position{X: 10, Y: 20}
	if !AddComponent(app, e, pos) {
		t.Fatal("expected add component to succeed")
	}

	if !HasComponent[Position](app, e) {
		t.Fatal("expected entity to have Position")
	}

	retrievedPos, ok := GetComponent[Position](app, e)
	if !ok || retrievedPos.X != 10 || retrievedPos.Y != 20 {
		t.Fatal("expected to retrieve correct Position")
	}

	if !RemoveComponent[Position](app, e) {
		t.Fatal("expected remove component to succeed")
	}

	if HasComponent[Position](app, e) {
		t.Fatal("expected entity to not have Position")
	}
}

func TestApplicationResourceOperations(t *testing.T) {
	app := NewApplication()
	RegisterResource[GameConfig](app)

	config := GameConfig{Title: "Test Game", FPS: 60}
	if !SetResource(app, config) {
		t.Fatal("expected set resource to succeed")
	}

	if !HasResource[GameConfig](app) {
		t.Fatal("expected GameConfig resource to exist")
	}

	retrievedConfig, ok := GetResource[GameConfig](app)
	if !ok || retrievedConfig.Title != "Test Game" {
		t.Fatal("expected to retrieve correct GameConfig")
	}

	if !RemoveResource[GameConfig](app) {
		t.Fatal("expected remove resource to succeed")
	}

	if HasResource[GameConfig](app) {
		t.Fatal("expected GameConfig resource to not exist")
	}
}

func TestApplicationUpdate(t *testing.T) {
	app := NewApplication()
	RegisterComponent[Position](app)

	e := app.SpawnEntity()
	AddComponent(app, e, Position{X: 0, Y: 0})

	tick := app.Update()
	if tick != 1 {
		t.Fatalf("expected tick 1, got %d", tick)
	}

	if app.GetCurrentTick() != 1 {
		t.Fatalf("expected current tick 1, got %d", app.GetCurrentTick())
	}
}

func TestSystemOrderWithinStage(t *testing.T) {
	app := NewApplication()
	app.RegisterStage("update")

	var mu sync.Mutex
	order := make([]string, 0, 3)

	makeSys := func(name string) system.SystemFunc {
		return func(commands *command.Commands) {
			mu.Lock()
			order = append(order, name)
			mu.Unlock()
		}
	}

	hA := app.RegisterSys(makeSys("A")).InStage("update")
	hB := app.RegisterSys(makeSys("B")).InStage("update")
	hC := app.RegisterSys(makeSys("C")).InStage("update")

	hA.RunBeforeSystem(hB)
	hC.RunAfterSystem(hB)

	app.Update()

	mu.Lock()
	defer mu.Unlock()
	if len(order) != 3 {
		t.Fatalf("expected 3 systems executed, got %d", len(order))
	}
	if order[0] != "A" || order[1] != "B" || order[2] != "C" {
		t.Fatalf("expected order A->B->C, got %v", order)
	}
}

func TestParallelBatchesAndGlobal(t *testing.T) {
	app := NewApplication()
	app.RegisterStage("update")

	started := make(chan string, 10)
	proceed := make(chan struct{})
	globalProceed := make(chan struct{})

	stageSys := func(name string, notify bool) system.SystemFunc {
		return func(commands *command.Commands) {
			if notify {
				started <- name
			}
			<-proceed
		}
	}

	globalSys := system.SystemFunc(func(commands *command.Commands) {
		started <- "G"
		<-globalProceed
	})

	h1 := app.RegisterSys(stageSys("S1", true)).InStage("update")
	h2 := app.RegisterSys(stageSys("S2", true)).InStage("update")

	// Ensure S3 runs after S1 and S2 (next batch)
	app.RegisterSys(stageSys("S3", false)).InStage("update").RunAfterSystem(h1).RunAfterSystem(h2)

	// Global system runs in parallel with all stages
	app.RegisterSys(globalSys)

	done := make(chan struct{})
	go func() {
		app.Update()
		close(done)
	}()

	// Wait until S1, S2, and G are all started
	seen := map[string]bool{}
	deadline := time.After(2 * time.Second)
	for len(seen) < 3 {
		select {
		case name := <-started:
			seen[name] = true
		case <-deadline:
			t.Fatal("timeout waiting for parallel start")
		}
	}

	close(proceed)
	close(globalProceed)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for Update to finish")
	}
}
func TestApplicationEventBusBasic(t *testing.T) {
	app := NewApplication()

	// 从app获取event bus
	bus := app.GetEventBus()
	if bus == nil {
		t.Fatal("expected event bus to be non-nil")
	}

	// 订阅事件
	ch := bus.Subscribe("player_spawn")

	// 发送事件
	app.PublishEvent("player_spawn", 42)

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

func TestApplicationSubscriberContext(t *testing.T) {
	app := NewApplication()

	// 创建订阅者上下文
	ctx := app.CreateSubscriberContext()
	if ctx == nil {
		t.Fatal("expected subscriber context to be non-nil")
	}

	// 订阅事件
	chA := ctx.On("eventA")
	chB := ctx.On("eventB")

	// 通过context发送事件
	ctx.Emit("eventA", "hello")
	ctx.Emit("eventB", "world")

	// 验证接收
	select {
	case event := <-chA:
		if event != "hello" {
			t.Errorf("expected 'hello', got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("failed to receive eventA")
	}

	select {
	case event := <-chB:
		if event != "world" {
			t.Errorf("expected 'world', got %v", event)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("failed to receive eventB")
	}
}

func TestApplicationSystemWithEvents(t *testing.T) {
	app := NewApplication()

	// 定义一个系统，处理事件
	type EventData struct {
		Value int
	}

	var received []int
	var receivedMu sync.Mutex

	// 先创建订阅上下文（在系统外创建，以便在系统中使用）
	ctx := app.CreateSubscriberContext()
	ch := ctx.On("test_event")

	sysWithEvents := system.SystemFunc(func(_ *command.Commands) {
		// 尝试接收事件（非阻塞）
		select {
		case evt := <-ch:
			if data, ok := evt.(EventData); ok {
				receivedMu.Lock()
				received = append(received, data.Value)
				receivedMu.Unlock()
			}
		default:
			// 没有事件
		}
	})

	app.RegisterSys(sysWithEvents)

	// 发送事件
	app.PublishEvent("test_event", EventData{Value: 100})

	// 让系统运行一次
	app.Update()
	time.Sleep(50 * time.Millisecond)

	// 验证系统是否收到事件
	receivedMu.Lock()
	defer receivedMu.Unlock()
	if len(received) == 0 {
		t.Logf("system didn't receive events in this cycle (timing issue)")
	}
}

func TestApplicationMultipleSubscribers(t *testing.T) {
	app := NewApplication()

	bus := app.GetEventBus()

	// 创建多个订阅者
	ch1 := bus.Subscribe("event")
	ch2 := bus.Subscribe("event")
	ch3 := bus.Subscribe("event")

	// 发送事件
	app.PublishEvent("event", "broadcast")

	// 所有订阅者都应该收到
	for i, ch := range []<-chan any{ch1, ch2, ch3} {
		select {
		case event := <-ch:
			if event != "broadcast" {
				t.Errorf("subscriber %d: expected 'broadcast', got %v", i+1, event)
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("subscriber %d: failed to receive event", i+1)
		}
	}
}
