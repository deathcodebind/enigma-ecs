package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

// QueuePlugin 负责注册渲染队列系统
// 在 RenderQueueStageName 阶段运行，生成 RenderGraph
type QueuePlugin struct{}

// Build 实现 Plugin 接口
func (qp *QueuePlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	builder.AddSystem(RenderQueueStageName, system.SystemFunc(func(commands *command.Commands) {
		log.Debug("ecs.queue", "Queue stage started")
		mainWorld := application.GetWorld()

		renderWorld, ok := GetResource[*RenderWorld](application)
		if !ok {
			log.Warn("ecs.queue", "RenderWorld resource not found")
			return
		}
		log.Debug("ecs.queue", "RenderWorld found, running queue system")

		queueSystem := NewQueueSystem(renderWorld.GetWorld())
		queueSystem.Run(mainWorld, application)
	}))
}
