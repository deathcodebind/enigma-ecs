package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
)

// WindowPlugin 处理窗口事件的插件
// 注意：窗口初始化在 defaultRunner 的主线程中完成
// 这个插件只在 Update 阶段监听窗口关闭事件
// 注意：AppExit 事件的处理由 AppExitHandlerPlugin 统一处理
type WindowPlugin struct{}

// Build 实现 Plugin 接口
func (wp *WindowPlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	// 预先注册 Window 资源类型（在 Build 时）
	// 这样资源类型就全局可见，SetResource 可以在任何线程上调用
	log.Debug("ecs.window", "Pre-registering Window resource type")
	RegisterResource[*Window](application)

	// 在 Update 阶段检查窗口是否应该关闭
	builder.AddSystem(UpdateStageName, system.SystemFunc(func(commands *command.Commands) {
		window, ok := GetResource[*Window](application)
		if !ok {
			return
		}

		if window.ShouldClose() {
			log.Info("ecs.window", "Window closed event detected, sending AppExit")
			(&AppExit{ExitCode: 0, Reason: "window closed"}).Emit(application)
		}
	}))
}
