package main

import (
	"fmt"

	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/system"
)

func main() {
	builder := ecs.NewApplicationBuilder().
		WithWindowConfig(ecs.WindowConfig{
			Title:  "Enigma ECS - Window Example",
			Width:  1024,
			Height: 768,
		}).
		AddPlugins(ecs.DefaultPlugins())
	app := builder.GetApplication()

	// 添加系统
	builder.AddSystem(ecs.UpdateStageName, system.SystemFunc(func(commands *command.Commands) {
		if window, ok := ecs.GetResource[*ecs.Window](app); ok {
			if window.ShouldClose() {
				fmt.Println("窗口关闭，退出应用")
				(&ecs.AppExit{ExitCode: 0, Reason: "window closed"}).Emit(app)
			}
		}
	}))

	// 运行应用（在主线程执行 runner）
	if err := builder.Run(); err != nil {
		fmt.Printf("应用错误: %v\n", err)
		return
	}

	fmt.Println("应用已关闭")
}
