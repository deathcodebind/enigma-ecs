package main

import (
	"fmt"
	"runtime"
	"time"

	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/system"
)

var (
	appWindow  *ecs.Window
	shouldExit bool
)

func main() {
	// 将主 goroutine 锁定到主线程（macOS GLFW 要求）
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// 在主线程初始化窗口（macOS 要求）
	initializer := ecs.NewWindowInitializer(
		ecs.WindowConfig{
			Title:  "Enigma ECS - Window Example",
			Width:  1024,
			Height: 768,
		},
	)

	builder := ecs.NewApplicationBuilder()
	app := builder.GetApplication()

	// 在主线程初始化窗口（必须在设置 runner 之前）
	if err := initializer.InitializeForApp(app); err != nil {
		fmt.Printf("窗口初始化失败: %v\n", err)
		return
	}

	// 创建退出事件发射器
	emitExit := func() {
		shouldExit = true
		(&ecs.AppExit{ExitCode: 0, Reason: "window closed"}).Emit(app)
	}

	// 添加系统
	builder.AddSystem(ecs.UpdateStageName, system.SystemFunc(func(commands *command.Commands) {
		if window, ok := ecs.GetResource[ecs.Window](app); ok {
			appWindow = &window

			if window.ShouldClose() {
				fmt.Println("窗口关闭，退出应用")
				emitExit()
			}
		}
	}))

	// 设置自定义 App Runner：主线程拥有事件循环
	// Runner 在主线程执行，负责窗口事件轮询和系统更新调用
	builder.SetRunner(func(appInstance *ecs.Application) error {
		// 运行启动 stage
		fmt.Println("应用启动")
		appInstance.UpdateStage(ecs.StartupStageName)

		// 主线程事件循环
		ticker := time.NewTicker(time.Second / 60) // 60 FPS
		defer ticker.Stop()

		fmt.Println("进入主事件循环")

		for {
			select {
			case <-appInstance.GetAppExitChannel():
				fmt.Println("收到退出信号")
				return nil

			case <-ticker.C:
				// 在主线程轮询 GLFW 事件（macOS 要求）
				if appWindow != nil {
					appWindow.PollEvents()
				}

				// 更新时间
				if t := appInstance.GetTime(); t != nil {
					t.Update()
					ecs.SetResource(appInstance, *t)
				}

				// 执行所有 stage（按顺序）
				appInstance.UpdateStage(ecs.PreUpdateStageName)
				appInstance.UpdateStage(ecs.UpdateStageName)
				appInstance.UpdateStage(ecs.PostUpdateStageName)
				appInstance.UpdateStage(ecs.RenderStageName)
				appInstance.UpdateStage(ecs.PostRenderStageName)

				// 处理存储的事件
				appInstance.ProcessStoredEvents()
			}
		}
	})

	// 运行应用（在主线程执行 runner）
	if err := builder.Run(); err != nil {
		fmt.Printf("应用错误: %v\n", err)
		return
	}

	// 清理资源
	if appWindow != nil {
		appWindow.Destroy()
	}

	fmt.Println("应用已关闭")
}
