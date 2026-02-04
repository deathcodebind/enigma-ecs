package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

var appWindow *ecs.Window

func main() {
	// 初始化日志系统
	log.AddHandler(log.NewStdoutHandler())
	
	log.Info("app", "Triangle renderer example")

	// 创建应用构建器
	builder := ecs.NewApplicationBuilder().
		WithWindowConfig(ecs.WindowConfig{
			Title:  "Enigma ECS - Triangle",
			Width:  1024,
			Height: 768,
		})

	app := builder.GetApplication()

	// 使用有序默认插件
	// - ComponentRegistryPlugin (Order=10) - 注册所有组件类型
	// - WindowPlugin (Order=20) - 初始化窗口资源
	// - TimePlugin (Order=30) - 提供时间资源
	// - RenderPlugin (Order=40) - 使用窗口初始化渲染系统
	// - AppExitHandlerPlugin (Order=50) - 处理应用退出事件
	defaultPlugins := ecs.DefaultPlugins()
	builder.AddPlugins(defaultPlugins)

	// 在 Startup 中创建 RenderSurface
	// 使用 RegisterSys 以支持显式执行顺序
	renderSurfaceHandle := app.RegisterSys(system.SystemFunc(func(cmd *command.Commands) {
		log.Info("app", "Startup: Creating RenderSurface", "currentTick", app.GetCurrentTick())
		
		// 检查 Window 资源
		window, ok := ecs.GetResource[*ecs.Window](app)
		if !ok {
			log.Error("app", "Window resource not found in renderSurface system")
			return
		}
		log.Info("app", "Window resource found")
		appWindow = window

		renderDevice, ok := ecs.GetResource[*ecs.RenderDevice](app)
		if !ok {
			log.Error("app", "RenderDevice resource not found")
			return
		}
		renderAdapter, ok := ecs.GetResource[*ecs.RenderAdapter](app)
		if !ok {
			log.Error("app", "RenderAdapter resource not found")
			return
		}

		if _, ok := ecs.GetResource[*ecs.RenderSurface](app); ok {
			log.Info("app", "RenderSurface already created")
			return
		}

		width, height := window.GetSize()
		surface, err := ecs.NewRenderSurface(
			renderDevice,
			renderAdapter,
			window.GetSurface(),
			width,
			height,
			app.GetCurrentTick(),
		)
		if err != nil {
			log.Error("app", "Failed to create RenderSurface", "error", err)
			return
		}

		ecs.RegisterResource[*ecs.RenderSurface](app)
		ecs.SetResource(app, surface)
		log.Info("app", "RenderSurface created successfully")
	})).InStage(ecs.StartupStageName)

	// 启动系统：创建相机和三角形
	// 使用 RunAfter 确保在 renderSurface 系统之后执行
	_ = app.RegisterSys(system.SystemFunc(func(cmd *command.Commands) {
		cameraEntity := cmd.Spawn()
		cam := cmd.WithEntity(cameraEntity)
		command.AddComponent(cam, ecs.NewCamera2D())
		command.AddComponent(cam, ecs.NewOrthographicProjection(1024, 768))
		command.AddComponent(cam, ecs.NewTransform())
		command.AddComponent(cam, ecs.NewViewProjection())
		log.Info("app", "Created camera entity")

		triangleEntity := cmd.Spawn()
		tri := cmd.WithEntity(triangleEntity)
		command.AddComponent(tri, ecs.NewTriangleMesh())
		command.AddComponent(tri, ecs.NewMaterial())
		command.AddComponent(tri, ecs.NewTransform())
		log.Info("app", "Created triangle entity")
	})).InStage(ecs.StartupStageName).RunAfterSystem(renderSurfaceHandle)

	// 使用默认 runner（自动处理主线程锁定和完整的更新循环）
	err := builder.Run()

	if err != nil {
		log.Error("app", "Application error", "error", err)
	}

	if appWindow != nil {
		appWindow.Destroy()
	}
}
