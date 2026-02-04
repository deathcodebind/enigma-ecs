package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/log"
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
	
	// 预先注册 Time 资源类型（在 Build 时）
	log.Debug("ecs.time", "Pre-registering Time resource type")
	RegisterResource[Time](application)
	
	// 初始化 Time 资源值
	timeRes := NewTime()
	SetResource(application, *timeRes)
}
