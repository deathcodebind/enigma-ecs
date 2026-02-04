package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

// RenderExecutePlugin 负责注册渲染执行系统
// 在 RenderStageName 阶段运行，执行 GPU 绘制
type RenderExecutePlugin struct{}

// Build 实现 Plugin 接口
func (rp *RenderExecutePlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	builder.AddSystem(RenderStageName, system.SystemFunc(func(commands *command.Commands) {
		log.Debug("ecs.render", "Render stage started")
		mainWorld := application.GetWorld()

		renderWorld, ok := GetResource[*RenderWorld](application)
		if !ok {
			log.Warn("ecs.render", "RenderWorld resource not found")
			return
		}
		log.Debug("ecs.render", "RenderWorld found, running render system")

		renderSystem := NewRenderSystem(renderWorld.GetWorld())
		renderSystem.Run(mainWorld, application)
	}))
}
