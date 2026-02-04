package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

// ExtractPlugin 负责注册相机提取系统
// 在 RenderExtractStageName 阶段运行，将主世界的数据提取到渲染世界
type ExtractPlugin struct{}

// Build 实现 Plugin 接口
func (ep *ExtractPlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	// 在 RenderExtract 阶段添加系统
	builder.AddSystem(RenderExtractStageName, system.SystemFunc(func(commands *command.Commands) {
		log.Debug("ecs.extract", "Extract stage started")
		// 获取主世界
		mainWorld := application.GetWorld()

		// 获取渲染世界
		renderWorld, ok := GetResource[*RenderWorld](application)
		if !ok {
			log.Warn("ecs.extract", "RenderWorld resource not found")
			return
		}
		log.Debug("ecs.extract", "RenderWorld found")

		// 创建并运行相机提取系统
		extractSystem := NewExtractCameraSystem(renderWorld.GetWorld())
		extractSystem.Run(mainWorld, commands)
	}))
}
