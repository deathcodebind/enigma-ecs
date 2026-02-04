package ecs

import (
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/world"
	"sync"
	"sync/atomic"
	"testing"
)

type benchPosition struct {
	X, Y float64
}

type benchVelocity struct {
	DX, DY float64
}

const benchEntityCount = 10000

var (
	benchInitOnce      sync.Once
	benchWorld         *world.World
	benchEntities      []world.EntityID
	benchComponentsSet atomic.Bool
)

func initBenchWorld() {
	benchWorld = world.NewWorld()
	store.Register[benchPosition]()
	store.Register[benchVelocity]()

	benchEntities = make([]world.EntityID, benchEntityCount)
	for i := 0; i < benchEntityCount; i++ {
		benchEntities[i] = benchWorld.SpawnEntity()
	}
}

func getBenchWorld() (*world.World, []world.EntityID) {
	benchInitOnce.Do(initBenchWorld)
	return benchWorld, benchEntities
}

func ensureBenchComponentsAdded() {
	if benchComponentsSet.Load() {
		return
	}

	w, entities := getBenchWorld()
	for i, entity := range entities {
		_ = world.AddComponent(w, entity, benchPosition{X: float64(i), Y: float64(i)})
		_ = world.AddComponent(w, entity, benchVelocity{DX: 1, DY: 1})
	}
	benchComponentsSet.Store(true)
}

func BenchmarkSpawnEntity(b *testing.B) {
	w := world.NewWorld()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = w.SpawnEntity()
	}
}

func BenchmarkAddComponents(b *testing.B) {
	w, entities := getBenchWorld()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entity := entities[i%benchEntityCount]
		_ = world.AddComponent(w, entity, benchPosition{X: float64(i), Y: float64(i)})
		_ = world.AddComponent(w, entity, benchVelocity{DX: 1, DY: 1})
	}
	benchComponentsSet.Store(true)
}

func BenchmarkGetComponent(b *testing.B) {
	ensureBenchComponentsAdded()
	w, entities := getBenchWorld()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = world.GetComponent[benchPosition](w, entities[i%benchEntityCount])
	}
}
