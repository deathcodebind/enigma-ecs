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

// 事件流测试系统
type emitEventSystem struct{}

func (s emitEventSystem) Run(ctx *system.Context) {
	if ctx != nil && ctx.Events != nil {
		ctx.Events.Write("hello")
	}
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
func TestApplicationEventStreamBasic(t *testing.T) {
	app := NewApplication()

	writer := app.GetEventWriter()
	reader := app.GetEventReader()
	if writer == nil || reader == nil {
		t.Fatal("expected event writer/reader to be non-nil")
	}

	if ok := writer.Write(42); !ok {
		t.Fatal("expected event write to succeed")
	}

	evt, ok := reader.Read()
	if !ok {
		t.Fatal("expected to read event")
	}
	if evt != 42 {
		t.Fatalf("expected 42, got %v", evt)
	}

	// no event available
	if _, ok := reader.Read(); ok {
		t.Fatal("expected no event available")
	}
}

func TestApplicationSystemEventStream(t *testing.T) {
	app := NewApplication()

	app.RegisterSys(emitEventSystem{})
	app.Update()

	reader := app.GetEventReader()
	if reader == nil {
		t.Fatal("expected event reader to be non-nil")
	}

	evt, ok := reader.Read()
	if !ok {
		t.Fatal("expected to read event from system")
	}
	if evt != "hello" {
		t.Fatalf("expected 'hello', got %v", evt)
	}
}
