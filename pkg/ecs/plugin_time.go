package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
)

// TimePlugin 时间系统插件
// 自动注册 Time 资源
type TimePlugin struct{}

// Build 实现 Plugin 接口
func (tp TimePlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}
	
	// 获取应用实例
	application := builder.GetApplication()
	
	// 在 Startup stage 注册并初始化 Time 资源
	builder.AddSystem(StartupStageName, system.SystemFunc(func(commands *command.Commands) {
		// 注册并初始化 Time 资源
		timeRes := NewTime()
		RegisterResource[Time](application)
		SetResource(application, *timeRes)
	}))
}
