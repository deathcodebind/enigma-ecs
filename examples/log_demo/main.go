package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

type TestComponent struct {
	Value int
}

func main() {
	// 演示框架内置调试日志的三种常用场景

	println("\n=== Scenario 1: Production (Info Level) ===")
	println("只显示应用启动、关闭等关键事件")
	runExample(log.LevelInfo)

	println("\n\n=== Scenario 2: Development (Debug Level) ===")
	println("显示实体创建、组件操作等调试信息")
	runExample(log.LevelDebug)

	println("\n\n=== Scenario 3: Deep Debugging (Trace Level) ===")
	println("显示完整的系统执行流程和每帧操作")
	runExample(log.LevelTrace)
}

func runExample(level log.Level) {
	// 使用框架内置的调试日志 API - 只需一行代码！
	builder := ecs.NewApplicationBuilder().EnableDebugLog(level)
	app := builder.GetApplication()

	// 为自己的应用代码添加日志包
	log.Subscribe("myapp")
	store.Register[TestComponent]()

	// Startup system to create an entity
	startupSys := system.SystemFunc(func(cmd *command.Commands) {
		log.Info("myapp", "Creating test entity")
		entity := cmd.Spawn()
		ec := cmd.WithEntity(entity)
		command.AddComponent(ec, TestComponent{Value: 42})
	})

	// Update system (runs 3 times then exits)
	frameCount := 0
	updateSys := system.SystemFuncQuery(func(query *system.QueryContext) {
		frameCount++
		if frameCount == 1 {
			log.Info("myapp", "Update system running")
		}
		if frameCount >= 3 {
			log.Info("myapp", "Stopping after 3 frames")
			(&ecs.AppExit{ExitCode: 0, Reason: "test complete"}).Emit(app)
		}
	})

	builder.AddSystem("startup", startupSys)
	builder.AddSystem("update", updateSys)
	builder.SetTargetFPS(100) // Fast for testing

	builder.Run()
}
