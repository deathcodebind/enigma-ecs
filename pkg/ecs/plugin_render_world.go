package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
)

// RenderWorldPlugin 负责创建和管理渲染世界资源
// 必须在所有其他渲染插件之前初始化
type RenderWorldPlugin struct{}

// Build 实现 Plugin 接口
func (rp *RenderWorldPlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	// 在 Startup 阶段创建并注册 RenderWorld 资源（Startup 之前执行）
	_ = application.RegisterSys(system.SystemFunc(func(commands *command.Commands) {
		log.Debug("ecs.render_world", "Initializing RenderWorld plugin")
		// 创建渲染世界
		renderWorld := NewRenderWorld()
		RegisterResource[*RenderWorld](application)
		SetResource(application, renderWorld)
		log.Debug("ecs.render_world", "RenderWorld created and registered")

		// 在渲染世界中创建渲染图资源
		rw := renderWorld.GetWorld()
		if !world.HasResource[*RenderGraph](rw) {
			world.RegisterResource[*RenderGraph](rw)
			world.SetResource(rw, NewRenderGraph())
			log.Debug("ecs.render_graph", "RenderGraph created in render world")
		}
	})).RunBefore("stage:" + StartupStageName)
}
