package event

import (
	"enigma-ecs/pkg/ecs/types"
	"testing"
)

// 测试事件类型
type PlayerSpawnEvent struct {
	BaseEvent
	Name  string
	Level int
}

type EnemyDeathEvent struct {
	BaseEvent
	Reason string
	Loot   int
}

type ItemPickupEvent struct {
	BaseEvent
	ItemID string
	Count  int
}

func TestBaseEventSourceTarget(t *testing.T) {
	be := NewBaseEvent()

	if be.HasSource() {
		t.Error("new event should not have source")
	}
	if be.HasTarget() {
		t.Error("new event should not have target")
	}
	if !be.IsBroadcast() {
		t.Error("event without target should be broadcast")
	}
}

func TestBaseEventWithIDs(t *testing.T) {
	source := types.EntityID{Index: 1, Generation: 1}
	target := types.EntityID{Index: 2, Generation: 1}

	be := NewBaseEventWithIDs(source, target)

	if be.GetSource() != source {
		t.Errorf("expected source %v, got %v", source, be.GetSource())
	}
	if be.GetTarget() != target {
		t.Errorf("expected target %v, got %v", target, be.GetTarget())
	}
	if be.HasSource() == false {
		t.Error("event should have source")
	}
	if be.HasTarget() == false {
		t.Error("event should have target")
	}
	if be.IsBroadcast() {
		t.Error("event with target should not be broadcast")
	}
}

func TestBaseEventSetMethods(t *testing.T) {
	be := NewBaseEvent()
	source := types.EntityID{Index: 10, Generation: 1}
	target := types.EntityID{Index: 20, Generation: 1}

	be.SetSource(source)
	be.SetTarget(target)

	if be.GetSource() != source {
		t.Errorf("expected source %v, got %v", source, be.GetSource())
	}
	if be.GetTarget() != target {
		t.Errorf("expected target %v, got %v", target, be.GetTarget())
	}
}

func TestEventInterfaceImplementation(t *testing.T) {
	source := types.EntityID{Index: 1, Generation: 1}
	target := types.EntityID{Index: 2, Generation: 1}

	evt := PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source, target),
		Name:      "Alice",
		Level:     5,
	}

	// 测试Event接口实现
	var e Event = &evt
	if e.GetSource() != source {
		t.Errorf("event interface: expected source %v, got %v", source, e.GetSource())
	}
	if e.GetTarget() != target {
		t.Errorf("event interface: expected target %v, got %v", target, e.GetTarget())
	}
}

func TestObserverWithSourceFilter(t *testing.T) {
	obs := NewObserver()

	source := types.EntityID{Index: 1, Generation: 1}
	otherSource := types.EntityID{Index: 2, Generation: 1}

	var received []*PlayerSpawnEvent
	AddListenerForSource(obs, func(evt *PlayerSpawnEvent) {
		received = append(received, evt)
	}, source)

	// 发送来自source的事件
	evt1 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source, types.EntityID{}),
		Name:      "Alice",
		Level:     5,
	}
	Emit(obs, evt1)

	// 发送来自otherSource的事件（应该被过滤）
	evt2 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(otherSource, types.EntityID{}),
		Name:      "Bob",
		Level:     3,
	}
	Emit(obs, evt2)

	// 只应该收到第一个事件
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	if received[0].Name != "Alice" {
		t.Errorf("expected Alice, got %s", received[0].Name)
	}
}

func TestObserverWithTargetFilter(t *testing.T) {
	obs := NewObserver()

	target := types.EntityID{Index: 10, Generation: 1}
	otherTarget := types.EntityID{Index: 20, Generation: 1}

	var received []*PlayerSpawnEvent
	AddListenerForTarget(obs, func(evt *PlayerSpawnEvent) {
		received = append(received, evt)
	}, target)

	// 发送针对target的事件
	evt1 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(types.EntityID{}, target),
		Name:      "Alice",
		Level:     5,
	}
	Emit(obs, evt1)

	// 发送广播事件（没有target）
	evt2 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEvent(),
		Name:      "Bob",
		Level:     3,
	}
	Emit(obs, evt2)

	// 发送针对其他target的事件（应该被过滤）
	evt3 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(types.EntityID{}, otherTarget),
		Name:      "Charlie",
		Level:     4,
	}
	Emit(obs, evt3)

	// 应该收到两个事件（第一个和广播）
	if len(received) != 2 {
		t.Errorf("expected 2 events, got %d", len(received))
	}
}

func TestObserverWithSourceAndTargetFilter(t *testing.T) {
	obs := NewObserver()

	source := types.EntityID{Index: 1, Generation: 1}
	target := types.EntityID{Index: 10, Generation: 1}

	var received []*PlayerSpawnEvent
	AddListenerForSourceAndTarget(obs, func(evt *PlayerSpawnEvent) {
		received = append(received, evt)
	}, source, target)

	// 发送匹配的事件
	evt1 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source, target),
		Name:      "Alice",
		Level:     5,
	}
	Emit(obs, evt1)

	// 发送广播事件（来自source但没有target）
	evt2 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source, types.EntityID{}),
		Name:      "Bob",
		Level:     3,
	}
	Emit(obs, evt2)

	// 发送不匹配source的事件
	evt3 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(types.EntityID{Index: 2, Generation: 1}, target),
		Name:      "Charlie",
		Level:     4,
	}
	Emit(obs, evt3)

	// 应该收到两个事件（第一个和第二个）
	if len(received) != 2 {
		t.Errorf("expected 2 events, got %d", len(received))
	}
}

func TestObserverMultipleEventTypes(t *testing.T) {
	obs := NewObserver()

	source1 := types.EntityID{Index: 1, Generation: 1}
	source2 := types.EntityID{Index: 2, Generation: 1}

	var spawnEvents []*PlayerSpawnEvent
	var deathEvents []*EnemyDeathEvent

	AddListenerForSource(obs, func(evt *PlayerSpawnEvent) {
		spawnEvents = append(spawnEvents, evt)
	}, source1)

	AddListenerForSource(obs, func(evt *EnemyDeathEvent) {
		deathEvents = append(deathEvents, evt)
	}, source2)

	// 发送PlayerSpawnEvent
	spawnEvt := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source1, types.EntityID{}),
		Name:      "Alice",
		Level:     5,
	}
	Emit(obs, spawnEvt)

	// 发送EnemyDeathEvent
	deathEvt := &EnemyDeathEvent{
		BaseEvent: NewBaseEventWithIDs(source2, types.EntityID{}),
		Reason:    "killed",
		Loot:      100,
	}
	Emit(obs, deathEvt)

	// 验证
	if len(spawnEvents) != 1 {
		t.Errorf("expected 1 spawn event, got %d", len(spawnEvents))
	}
	if len(deathEvents) != 1 {
		t.Errorf("expected 1 death event, got %d", len(deathEvents))
	}
}

func TestObserverStoredEventsWithFilter(t *testing.T) {
	obs := NewObserver()

	source := types.EntityID{Index: 1, Generation: 1}
	otherSource := types.EntityID{Index: 2, Generation: 1}

	var received []*PlayerSpawnEvent
	AddListenerForSource(obs, func(evt *PlayerSpawnEvent) {
		received = append(received, evt)
	}, source)

	// 存储来自source的事件
	evt1 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source, types.EntityID{}),
		Name:      "Alice",
		Level:     5,
	}
	Store(obs, evt1)

	// 存储来自otherSource的事件
	evt2 := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(otherSource, types.EntityID{}),
		Name:      "Bob",
		Level:     3,
	}
	Store(obs, evt2)

	// 处理存储的事件
	obs.ProcessStored()

	// 只应该收到第一个事件
	if len(received) != 1 {
		t.Errorf("expected 1 event, got %d", len(received))
	}
	if received[0].Name != "Alice" {
		t.Errorf("expected Alice, got %s", received[0].Name)
	}
}

func TestEventFilters(t *testing.T) {
	source := types.EntityID{Index: 1, Generation: 1}
	target := types.EntityID{Index: 10, Generation: 1}

	evt := &PlayerSpawnEvent{
		BaseEvent: NewBaseEventWithIDs(source, target),
		Name:      "Alice",
		Level:     5,
	}

	// 测试SourceFiltered
	sourceFilter := SourceFiltered(source)
	if !sourceFilter(evt) {
		t.Error("SourceFiltered should return true for matching source")
	}

	sourceFilter2 := SourceFiltered(types.EntityID{Index: 2, Generation: 1})
	if sourceFilter2(evt) {
		t.Error("SourceFiltered should return false for non-matching source")
	}

	// 测试TargetFiltered
	targetFilter := TargetFiltered(target)
	if !targetFilter(evt) {
		t.Error("TargetFiltered should return true for matching target")
	}

	// 广播事件应该被TargetFiltered接受
	broadcastEvt := &PlayerSpawnEvent{
		BaseEvent: NewBaseEvent(),
		Name:      "Bob",
		Level:     3,
	}
	if !targetFilter(broadcastEvt) {
		t.Error("TargetFiltered should return true for broadcast event")
	}
}
