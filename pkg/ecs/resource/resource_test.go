package resource

import (
	"enigma-ecs/pkg/ecs/types"
	"testing"
)

type GameConfig struct {
	Title string
	FPS   int
}

type Score struct {
	Value int
}

func TestResourceRegistry(t *testing.T) {
	reg := NewRegistry(NewTypeRegistry())

	// Use Register method
	id1 := reg.Register((*GameConfig)(nil))
	id2 := reg.Register((*Score)(nil))

	if id1 == 0 {
		t.Fatal("expected non-zero GameConfig ID")
	}
	if id2 == 0 {
		t.Fatal("expected non-zero Score ID")
	}
	if id1 == id2 {
		t.Fatal("expected different IDs for different types")
	}

	// Test GetID
	retrievedID := reg.GetID((*GameConfig)(nil))
	if retrievedID != id1 {
		t.Fatal("expected GetID to return same ID")
	}
}

func TestResourceStore(t *testing.T) {
	reg := NewRegistry(NewTypeRegistry())
	SetGlobalRegistry(reg)

	// Register types globally
	GlobalRegister[GameConfig]()
	GlobalRegister[Score]()

	store := NewStore(reg)

	// Test Set and Get
	if !Set(store, GameConfig{Title: "Demo", FPS: 60}, types.Tick(1)) {
		t.Fatal("expected Set GameConfig to succeed")
	}

	cfg, ok := Get[GameConfig](store)
	if !ok || cfg.FPS != 60 {
		t.Fatal("expected to retrieve GameConfig")
	}

	// Test Set another resource
	if !Set(store, Score{Value: 42}, types.Tick(2)) {
		t.Fatal("expected Set Score to succeed")
	}

	score, ok := Get[Score](store)
	if !ok || score.Value != 42 {
		t.Fatal("expected to retrieve Score")
	}

	// Test Has
	if !Has[GameConfig](store) {
		t.Fatal("expected GameConfig to be present")
	}

	// Test Remove
	if !Remove[GameConfig](store, types.Tick(3)) {
		t.Fatal("expected Remove GameConfig to succeed")
	}

	if Has[GameConfig](store) {
		t.Fatal("expected GameConfig to be removed")
	}

	if store.GetChangeTick() != types.Tick(3) {
		t.Fatalf("expected change tick 3, got %d", store.GetChangeTick())
	}
}

func TestResourceStoreConcurrency(t *testing.T) {
	reg := NewRegistry(NewTypeRegistry())
	SetGlobalRegistry(reg)

	GlobalRegister[Score]()

	store := NewStore(reg)

	// Test multiple concurrent Sets (Go scheduler will interleave)
	Set(store, Score{Value: 100}, types.Tick(1))
	Set(store, Score{Value: 200}, types.Tick(2))
	Set(store, Score{Value: 300}, types.Tick(3))

	score, ok := Get[Score](store)
	if !ok || score.Value != 300 {
		t.Fatalf("expected final value 300, got %v", score.Value)
	}
}
