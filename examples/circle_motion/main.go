package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"fmt"
	"math"
)

type Position struct {
	X float64
	Y float64
}

type Motion struct {
	Angle        float64
	AngularSpeed float64
	Radius       float64
	CenterX      float64
	CenterY      float64
}

func main() {
	// 使用框架内置的调试日志功能
	// 取消注释下面的行来启用不同级别的调试日志：
	// builder := ecs.NewApplicationBuilder().EnableDebugLog(log.LevelInfo)    // 只看应用生命周期
	// builder := ecs.NewApplicationBuilder().EnableDebugLog(log.LevelDebug)   // 看实体/组件操作
	// builder := ecs.NewApplicationBuilder().EnableDebugLog(log.LevelTrace)   // 看完整执行流程

	builder := ecs.NewApplicationBuilder().SetTargetFPS(60)
	app := builder.GetApplication()
	emitExit := func() {
		(&ecs.AppExit{ExitCode: 0, Reason: "completed one circle"}).Emit(app)
	}

	store.Register[Position]()
	store.Register[Motion]()

	startupSys := system.SystemFunc(func(cmd *command.Commands) {
		entity := cmd.Spawn()

		radius := 5.0
		angularSpeed := 2 * math.Pi / 120.0 // 120 帧完成一圈

		ec := cmd.WithEntity(entity)
		command.AddComponent(ec, Position{X: radius, Y: 0})
		command.AddComponent(ec, Motion{
			Angle:        0,
			AngularSpeed: angularSpeed,
			Radius:       radius,
			CenterX:      0,
			CenterY:      0,
		})

		fmt.Println("spawned entity, start circular motion")
	})

	updateSys := system.SystemFuncQuery(func(q *system.QueryContext) {
		if q == nil {
			return
		}

		query := q.NewQuery()
		if query == nil {
			return
		}

		store.With[Position](query)
		store.With[Motion](query)
		entities := query.Execute()

		for _, entity := range entities {
			cm := q.Modifier(entity)
			if cm == nil {
				continue
			}

			motion, ok := store.Get[Motion](cm)
			if !ok {
				continue
			}

			angle := motion.Angle + motion.AngularSpeed
			motion.Angle = angle

			x := motion.CenterX + motion.Radius*math.Cos(angle)
			y := motion.CenterY + motion.Radius*math.Sin(angle)

			store.Set(cm, Position{X: x, Y: y})
			store.Set(cm, motion)

			fmt.Printf("angle=%.3f pos=(%.3f, %.3f)\n", angle, x, y)

			if angle >= 2*math.Pi {
				fmt.Println("completed one circle, exiting")
				emitExit()
			}
		}
	})

	builder.
		AddSystem(ecs.StartupStageName, startupSys).
		AddSystem(ecs.UpdateStageName, updateSys)

	if err := builder.Run(); err != nil {
		fmt.Printf("run error: %v\n", err)
	}
}
