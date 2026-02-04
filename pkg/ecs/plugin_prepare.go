package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

// PreparePlugin 负责注册资源准备系统
// 在 RenderPrepareStageName 阶段运行，准备 GPU 资源（缓冲区、纹理等）
type PreparePlugin struct{}

// Build 实现 Plugin 接口
func (pp *PreparePlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	// 在 RenderPrepare 阶段添加系统
	builder.AddSystem(RenderPrepareStageName, system.SystemFunc(func(commands *command.Commands) {
		log.Debug("ecs.prepare", "Prepare stage started")
		// 获取主世界
		mainWorld := application.GetWorld()

		// 获取渲染世界
		renderWorld, ok := GetResource[*RenderWorld](application)
		if !ok {
			log.Warn("ecs.prepare", "RenderWorld resource not found")
			return
		}
		log.Debug("ecs.prepare", "RenderWorld found, running prepare system")

		// 创建并运行准备系统
		prepareSystem := NewPrepareSystem(renderWorld.GetWorld())
		prepareSystem.Run(mainWorld, application)
	}))
}
