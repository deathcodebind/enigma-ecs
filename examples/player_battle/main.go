package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"fmt"
	"math/rand"
)

// 组件定义
type Attacker struct {
	Power int
}

type Defender struct {
	Defense int
}

type HP struct {
	Current int
	Max     int
}

type PlayerTag struct {
	Name string
}

// AttackCooldown 攻击冷却组件
type AttackCooldown struct {
	// CooldownTime 冷却时间（秒）
	CooldownTime float64
	// CurrentTime 当前冷却计时器（秒）
	CurrentTime float64
}

// IsReady 检查冷却是否完成
func (ac *AttackCooldown) IsReady() bool {
	return ac.CurrentTime >= ac.CooldownTime
}

// Reset 重置冷却计时器
func (ac *AttackCooldown) Reset() {
	ac.CurrentTime = 0
}

// Update 更新冷却计时器
func (ac *AttackCooldown) Update(deltaTime float64) {
	ac.CurrentTime += deltaTime
	if ac.CurrentTime > ac.CooldownTime {
		ac.CurrentTime = ac.CooldownTime
	}
}

// 事件定义
type AttackEvent struct {
	event.BaseEvent
}

type DamageEvent struct {
	event.BaseEvent
	Damage int
}

func main() {
	builder := ecs.NewApplicationBuilder().
		EnableDebugLog(log.LevelInfo).
		AddPlugins(ecs.DefaultCorePlugins())
	app := builder.GetApplication()

	// 注册组件
	store.Register[Attacker]()
	store.Register[Defender]()
	store.Register[HP]()
	store.Register[PlayerTag]()
	store.Register[AttackCooldown]()

	// 注册事件类型到运行时
	attackEventName := event.RegisterEventType[AttackEvent](AttackEvent{})
	damageEventName := event.RegisterEventType[DamageEvent](DamageEvent{})

	var player1Entity, player2Entity world.EntityID

	// 启动系统：创建两个玩家
	startupSys := system.SystemFunc(func(cmd *command.Commands) {
		// 创建玩家 1 - 攻击力更高，冷却时间 2 秒
		entity1 := cmd.Spawn()
		player1Entity = entity1
		ec1 := cmd.WithEntity(entity1)
		command.AddComponent(ec1, PlayerTag{Name: "玩家1"})
		command.AddComponent(ec1, Attacker{Power: 15})
		command.AddComponent(ec1, Defender{Defense: 5})
		command.AddComponent(ec1, HP{Current: 100, Max: 100})
		command.AddComponent(ec1, AttackCooldown{CooldownTime: 2.0, CurrentTime: 2.0}) // 初始可以立即攻击
		fmt.Printf("[启动] 创建玩家1: ID=%d, HP=100, 攻击力=15, 防御力=5, 冷却时间=2.0秒\n", entity1.Index)

		// 创建玩家 2 - 攻击力较低，但冷却时间更短 1.5 秒
		entity2 := cmd.Spawn()
		player2Entity = entity2
		ec2 := cmd.WithEntity(entity2)
		command.AddComponent(ec2, PlayerTag{Name: "玩家2"})
		command.AddComponent(ec2, Attacker{Power: 12})
		command.AddComponent(ec2, Defender{Defense: 8})
		command.AddComponent(ec2, HP{Current: 100, Max: 100})
		command.AddComponent(ec2, AttackCooldown{CooldownTime: 1.5, CurrentTime: 1.5}) // 初始可以立即攻击
		fmt.Printf("[启动] 创建玩家2: ID=%d, HP=100, 攻击力=12, 防御力=8, 冷却时间=1.5秒\n", entity2.Index)
	})

	// 战斗系统：基于冷却时间触发攻击
	battleSys := system.SystemFunc(func(cmd *command.Commands) {
		// 从资源系统获取 Time
		time, hasTime := ecs.GetResource[ecs.Time](app)
		if !hasTime {
			fmt.Println("警告：无法获取 Time 资源")
			return
		}
		
		deltaTime := time.DeltaTime
		componentStore := app.GetComponentStore()

		// 更新玩家1的冷却并检查是否可以攻击
		if cooldown1, hasCooldown := store.GetComponent[AttackCooldown](componentStore, player1Entity); hasCooldown {
			cooldown1.Update(deltaTime)
			
			if cooldown1.IsReady() {
				// 玩家 1 攻击玩家 2
				evt := AttackEvent{
					BaseEvent: event.NewBaseEventWithIDs(player1Entity, player2Entity),
				}
				fmt.Printf("\n[战斗 %.2fs] 玩家1 发起了攻击! (冷却完成)\n", time.ElapsedTime)
				app.StoreNamedEvent(attackEventName, evt)
				
				// 重置冷却
				cooldown1.Reset()
			}
			
			store.SetComponent(componentStore, player1Entity, cooldown1)
		}

		// 更新玩家2的冷却并检查是否可以攻击
		if cooldown2, hasCooldown := store.GetComponent[AttackCooldown](componentStore, player2Entity); hasCooldown {
			cooldown2.Update(deltaTime)
			
			if cooldown2.IsReady() {
				// 玩家 2 攻击玩家 1
				evt := AttackEvent{
					BaseEvent: event.NewBaseEventWithIDs(player2Entity, player1Entity),
				}
				fmt.Printf("\n[战斗 %.2fs] 玩家2 发起了攻击! (冷却完成)\n", time.ElapsedTime)
				app.StoreNamedEvent(attackEventName, evt)
				
				// 重置冷却
				cooldown2.Reset()
			}
			
			store.SetComponent(componentStore, player2Entity, cooldown2)
		}
	})

	// 注册观察器：处理攻击事件
	// trigger 是一个闭包，可以访问 app 和其他外部变量
	app.Observe(attackEventName, func(eventData any) {
		attackEvt, ok := eventData.(AttackEvent)
		if !ok {
			return
		}

		// 执行系统：查询攻击者和防守者的组件
		componentStore := app.GetComponentStore()
		
		// 获取攻击者组件 (Source)
		attacker, hasAttacker := store.GetComponent[Attacker](componentStore, attackEvt.GetSource())
		if !hasAttacker {
			return
		}

		// 获取防守者组件 (Target)
		defender, hasDefender := store.GetComponent[Defender](componentStore, attackEvt.GetTarget())
		if !hasDefender {
			return
		}

		// 伤害计算
		baseDamage := attacker.Power + rand.Intn(10) - 5
		actualDamage := baseDamage - defender.Defense/2
		if actualDamage < 1 {
			actualDamage = 1
		}

		fmt.Printf("  ├─ 伤害计算: 攻击力=%d, 防御力=%d, 计算伤害=%d\n",
			attacker.Power, defender.Defense, actualDamage)

		// 存储伤害事件
		damageEvt := DamageEvent{
			BaseEvent: event.NewBaseEventWithIDs(attackEvt.GetSource(), attackEvt.GetTarget()),
			Damage:    actualDamage,
		}
		fmt.Printf("  └─ 触发伤害事件\n")
		app.StoreNamedEvent(damageEventName, damageEvt)
	})

	// 注册观察器：处理伤害事件
	app.Observe(damageEventName, func(eventData any) {
		damageEvt, ok := eventData.(DamageEvent)
		if !ok {
			return
		}

		// 执行系统：扣 HP 并判断死亡
		componentStore := app.GetComponentStore()
		entity := damageEvt.GetTarget() // 伤害的目标是 Target

		// 获取 HP 和标签
		hp, hasHP := store.GetComponent[HP](componentStore, entity)
		if !hasHP {
			return
		}

		tag, hasTag := store.GetComponent[PlayerTag](componentStore, entity)
		if !hasTag {
			return
		}

		// 扣血
		hp.Current -= damageEvt.Damage
		if hp.Current < 0 {
			hp.Current = 0
		}

		fmt.Printf("  ├─ %s 受到 %d 点伤害\n", tag.Name, damageEvt.Damage)
		fmt.Printf("  └─ %s 当前 HP: %d/%d\n", tag.Name, hp.Current, hp.Max)

		// 更新 HP
		store.SetComponent(componentStore, entity, hp)

		// 检查死亡
		if hp.Current <= 0 {
			fmt.Printf("\n[游戏结束] %s 被击败了!\n", tag.Name)
			// 通过事件流发送退出事件（测试优先级机制）
			exitEvt := &ecs.AppExit{ExitCode: 0, Reason: fmt.Sprintf("%s 被击败", tag.Name)}
			exitEvt.Emit(app)
		}
	})

	builder.AddSystem(ecs.StartupStageName, startupSys)
	builder.AddSystem(ecs.UpdateStageName, battleSys)

	// 运行应用
	err := builder.Run()
	if err != nil {
		fmt.Printf("应用运行错误: %v\n", err)
	}
}
