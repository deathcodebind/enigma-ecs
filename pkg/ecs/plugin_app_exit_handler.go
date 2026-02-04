package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

// AppExitHandlerPlugin 专门处理 AppExit 事件的插件
// 在 LastStageName 阶段检查和处理所有 AppExit 事件
// 这确保了所有退出逻辑都集中在一个地方，避免分散的处理
type AppExitHandlerPlugin struct{}

// Build 实现 Plugin 接口
func (aeh AppExitHandlerPlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	// 在最后阶段处理 AppExit 事件
	// 这样可以确保所有其他系统都有机会处理该事件
	builder.AddSystem(LastStageName, system.SystemFunc(func(commands *command.Commands) {
		reader := application.GetEventReader()
		if reader == nil {
			return
		}

		// 检查是否有 AppExit 事件
		for {
			evt, ok := reader.Read()
			if !ok {
				break
			}

			switch e := evt.(type) {
			case *AppExit:
				log.Info("ecs.exit", "AppExit event received, shutting down", "reason", e.Reason, "code", e.ExitCode)
				application.Exit()
			case AppExit:
				log.Info("ecs.exit", "AppExit event received, shutting down", "reason", e.Reason, "code", e.ExitCode)
				application.Exit()
			}
		}
	}))
}
