package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
	"fmt"
)

type Transform struct {
	X float64
	Y float64
}

type Velocity struct {
	VX float64
	VY float64
}

func main() {
	fmt.Println("ECS Debug Logging Demo")
	fmt.Println("=====================")
	fmt.Println()

	fmt.Println("1. Without debug log:")
	runGame(false)

	fmt.Println()
	fmt.Println("2. With debug log (Info level):")
	fmt.Println("---")
	runGame(true)
}

func runGame(enableDebug bool) {
	builder := ecs.NewApplicationBuilder()

	if enableDebug {
		builder.EnableDebugLog(log.LevelInfo)
		log.Subscribe("game")
	}

	app := builder.GetApplication()

	store.Register[Transform]()
	store.Register[Velocity]()

	startupSys := system.SystemFunc(func(cmd *command.Commands) {
		if enableDebug {
			log.Info("game", "Creating entities")
		}

		for i := 0; i < 3; i++ {
			entity := cmd.Spawn()
			ec := cmd.WithEntity(entity)
			command.AddComponent(ec, Transform{X: float64(i * 10), Y: float64(i * 5)})
			command.AddComponent(ec, Velocity{VX: 1.0, VY: 0.5})
		}
	})

	frameCount := 0
	updateSys := system.SystemFuncQuery(func(query *system.QueryContext) {
		frameCount++
		if enableDebug && frameCount == 1 {
			log.Info("game", "Update system running")
		}
		if frameCount >= 5 {
			if enableDebug {
				log.Info("game", "Simulation complete")
			}
			(&ecs.AppExit{ExitCode: 0, Reason: "done"}).Emit(app)
		}
	})

	builder.AddSystem(ecs.StartupStageName, startupSys)
	builder.AddSystem(ecs.UpdateStageName, updateSys)
	builder.Run()
}
