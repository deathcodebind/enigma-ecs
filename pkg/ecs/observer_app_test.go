package ecs

import (
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/types"
	"sync"
	"testing"
)

// Application层事件测试类型
type GameSpawnEvent struct {
	event.BaseEvent
	EntityName string
	EntityType string
}

type DamageEvent struct {
	event.BaseEvent
	Damage int
	Type   string
}

type ScoreChangeEvent struct {
	event.BaseEvent
	Amount int
	Reason string
}

func TestApplicationObserveBasic(t *testing.T) {
	app := NewApplication()

	var received bool
	var receivedEvent *GameSpawnEvent

	// 基础监听
	Observe(app, func(evt *GameSpawnEvent) {
		received = true
		receivedEvent = evt
	})

	// 发送事件
	source := app.SpawnEntity()
	evt := &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(source, types.EntityID{}),
		EntityName: "Player",
		EntityType: "character",
	}
	EmitEvent(app, evt)

	if !received {
		t.Error("event was not received")
	}
	if receivedEvent.EntityName != "Player" {
		t.Errorf("expected Player, got %s", receivedEvent.EntityName)
	}
}

func TestApplicationObserveSource(t *testing.T) {
	app := NewApplication()

	player := app.SpawnEntity()
	enemy := app.SpawnEntity()

	var fromPlayer []*GameSpawnEvent
	var mu sync.Mutex

	// 只监听来自player的事件
	ObserveSource(app, func(evt *GameSpawnEvent) {
		mu.Lock()
		fromPlayer = append(fromPlayer, evt)
		mu.Unlock()
	}, player)

	// 从player发送事件
	playerEvt := &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(player, types.EntityID{}),
		EntityName: "Sword",
		EntityType: "weapon",
	}
	EmitEvent(app, playerEvt)

	// 从enemy发送事件
	enemyEvt := &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(enemy, types.EntityID{}),
		EntityName: "Fireball",
		EntityType: "spell",
	}
	EmitEvent(app, enemyEvt)

	mu.Lock()
	defer mu.Unlock()
	if len(fromPlayer) != 1 {
		t.Errorf("expected 1 event, got %d", len(fromPlayer))
	}
	if fromPlayer[0].EntityName != "Sword" {
		t.Errorf("expected Sword, got %s", fromPlayer[0].EntityName)
	}
}

func TestApplicationObserveTarget(t *testing.T) {
	app := NewApplication()

	attacker := app.SpawnEntity()
	player := app.SpawnEntity()

	var playerDamage []*DamageEvent
	var mu sync.Mutex

	// 只监听针对player的伤害事件
	ObserveTarget(app, func(evt *DamageEvent) {
		mu.Lock()
		playerDamage = append(playerDamage, evt)
		mu.Unlock()
	}, player)

	// 针对player的伤害
	playerDmg := &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(attacker, player),
		Damage:    10,
		Type:      "physical",
	}
	EmitEvent(app, playerDmg)

	// 广播伤害事件（没有target）
	broadcastDmg := &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(attacker, types.EntityID{}),
		Damage:    5,
		Type:      "aoe",
	}
	EmitEvent(app, broadcastDmg)

	mu.Lock()
	defer mu.Unlock()
	if len(playerDamage) != 2 {
		t.Errorf("expected 2 events, got %d", len(playerDamage))
	}
}

func TestApplicationObserveSourceAndTarget(t *testing.T) {
	app := NewApplication()

	player := app.SpawnEntity()
	enemy := app.SpawnEntity()

	var specific []*DamageEvent
	var mu sync.Mutex

	// 只监听来自player针对enemy的事件
	ObserveSourceAndTarget(app, func(evt *DamageEvent) {
		mu.Lock()
		specific = append(specific, evt)
		mu.Unlock()
	}, player, enemy)

	// 来自player针对enemy的伤害
	evt1 := &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(player, enemy),
		Damage:    15,
		Type:      "slash",
	}
	EmitEvent(app, evt1)

	// 来自player的广播伤害（没有target）
	evt2 := &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(player, types.EntityID{}),
		Damage:    5,
		Type:      "aoe",
	}
	EmitEvent(app, evt2)

	// 来自enemy针对player的伤害
	evt3 := &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(enemy, player),
		Damage:    20,
		Type:      "fireball",
	}
	EmitEvent(app, evt3)

	mu.Lock()
	defer mu.Unlock()
	if len(specific) != 2 {
		t.Errorf("expected 2 events, got %d", len(specific))
	}
}

func TestApplicationStoreEventWithFilter(t *testing.T) {
	app := NewApplication()

	player := app.SpawnEntity()
	enemy := app.SpawnEntity()

	var fromPlayer []*GameSpawnEvent
	var mu sync.Mutex

	// 监听来自player的事件
	ObserveSource(app, func(evt *GameSpawnEvent) {
		mu.Lock()
		fromPlayer = append(fromPlayer, evt)
		mu.Unlock()
	}, player)

	// 存储事件
	StoreEvent(app, &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(player, types.EntityID{}),
		EntityName: "Item1",
		EntityType: "loot",
	})

	StoreEvent(app, &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(enemy, types.EntityID{}),
		EntityName: "Item2",
		EntityType: "loot",
	})

	// 立即应该还没有收到
	mu.Lock()
	if len(fromPlayer) != 0 {
		t.Errorf("stored events should not be processed yet, got %d", len(fromPlayer))
	}
	mu.Unlock()

	// 处理存储的事件
	app.ProcessStoredEvents()

	// 现在应该只收到来自player的事件
	mu.Lock()
	defer mu.Unlock()
	if len(fromPlayer) != 1 {
		t.Errorf("expected 1 event, got %d", len(fromPlayer))
	}
}

func TestApplicationMultipleListenersPerEvent(t *testing.T) {
	app := NewApplication()

	entity := app.SpawnEntity()

	var count1, count2, count3 int
	var mu sync.Mutex

	// 添加多个监听器
	Observe(app, func(evt *GameSpawnEvent) {
		mu.Lock()
		count1++
		mu.Unlock()
	})

	Observe(app, func(evt *GameSpawnEvent) {
		mu.Lock()
		count2++
		mu.Unlock()
	})

	ObserveSource(app, func(evt *GameSpawnEvent) {
		mu.Lock()
		count3++
		mu.Unlock()
	}, entity)

	// 发送事件
	EmitEvent(app, &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(entity, types.EntityID{}),
		EntityName: "Test",
		EntityType: "test",
	})

	mu.Lock()
	defer mu.Unlock()
	if count1 != 1 || count2 != 1 || count3 != 1 {
		t.Errorf("expected all counts to be 1, got %d, %d, %d", count1, count2, count3)
	}
}

func TestApplicationComplexScenario(t *testing.T) {
	app := NewApplication()

	// 创建游戏实体
	player := app.SpawnEntity()
	enemy := app.SpawnEntity()
	boss := app.SpawnEntity()

	// 跟踪事件
	var playerSpawns, damageToPlayer, allDamages int
	var mu sync.Mutex

	// 监听player生成的事件
	ObserveSource(app, func(evt *GameSpawnEvent) {
		mu.Lock()
		playerSpawns++
		mu.Unlock()
	}, player)

	// 监听针对player的伤害
	ObserveTarget(app, func(evt *DamageEvent) {
		mu.Lock()
		damageToPlayer++
		mu.Unlock()
	}, player)

	// 监听所有伤害事件
	Observe(app, func(evt *DamageEvent) {
		mu.Lock()
		allDamages++
		mu.Unlock()
	})

	// 玩家发送事件
	EmitEvent(app, &GameSpawnEvent{
		BaseEvent:  event.NewBaseEventWithIDs(player, types.EntityID{}),
		EntityName: "Sword",
		EntityType: "weapon",
	})

	// 敌人伤害玩家
	EmitEvent(app, &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(enemy, player),
		Damage:    10,
		Type:      "slash",
	})

	// boss发送广播伤害
	EmitEvent(app, &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(boss, types.EntityID{}),
		Damage:    15,
		Type:      "aoe",
	})

	mu.Lock()
	defer mu.Unlock()

	// 验证
	if playerSpawns != 1 {
		t.Errorf("expected 1 player spawn event, got %d", playerSpawns)
	}
	if damageToPlayer != 2 {
		t.Errorf("expected 2 damage to player events, got %d", damageToPlayer)
	}
	if allDamages != 2 {
		t.Errorf("expected 2 all damage events, got %d", allDamages)
	}
}

func TestApplicationObserveWithCustomFilter(t *testing.T) {
	app := NewApplication()

	entity := app.SpawnEntity()

	var heavyDamage []*DamageEvent
	var mu sync.Mutex

	// 自定义过滤条件：只监听伤害超过10的事件
	ObserveWithFilter(app, func(evt *DamageEvent) {
		mu.Lock()
		heavyDamage = append(heavyDamage, evt)
		mu.Unlock()
	}, func(evt event.Event) bool {
		if dmg, ok := evt.(*DamageEvent); ok {
			return dmg.Damage > 10
		}
		return false
	})

	// 发送轻伤害
	EmitEvent(app, &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(entity, types.EntityID{}),
		Damage:    5,
		Type:      "tap",
	})

	// 发送重伤害
	EmitEvent(app, &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(entity, types.EntityID{}),
		Damage:    20,
		Type:      "slash",
	})

	// 发送重伤害
	EmitEvent(app, &DamageEvent{
		BaseEvent: event.NewBaseEventWithIDs(entity, types.EntityID{}),
		Damage:    15,
		Type:      "fireball",
	})

	mu.Lock()
	defer mu.Unlock()
	if len(heavyDamage) != 2 {
		t.Errorf("expected 2 heavy damage events, got %d", len(heavyDamage))
	}
}
