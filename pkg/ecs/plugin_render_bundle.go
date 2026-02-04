package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/log"
)

// RenderPluginBuilder 渲染插件构建器
// 支持链式配置渲染管线
type RenderPluginBuilder struct {
	enableDebugLog bool
}

// NewRenderPlugin 创建渲染插件构建器
func NewRenderPlugin() *RenderPluginBuilder {
	return &RenderPluginBuilder{
		enableDebugLog: false,
	}
}

// WithDebugLog 启用渲染管线的调试日志
func (rpb *RenderPluginBuilder) WithDebugLog(enable bool) *RenderPluginBuilder {
	rpb.enableDebugLog = enable
	return rpb
}

// Build 构建渲染插件
func (rpb *RenderPluginBuilder) Build() plugin.Plugin {
	return &renderPipeline{
		enableDebugLog: rpb.enableDebugLog,
	}
}

// renderPipeline 是渲染管线的完整实现
type renderPipeline struct {
	enableDebugLog bool
}

// Build 实现 Plugin 接口，注册所有渲染子插件
func (rp *renderPipeline) Build(app plugin.PluginContext) {
	// 依次注册渲染管线的各个组件
	(&RenderPlugin{}).Build(app)
	(&RenderWorldPlugin{}).Build(app)
	(&ExtractPlugin{}).Build(app)
	(&PreparePlugin{}).Build(app)
	(&QueuePlugin{}).Build(app)
	(&RenderExecutePlugin{}).Build(app)

	if rp.enableDebugLog {
		log.Debug("ecs.render", "RenderPlugin with debug logging enabled")
	}
}
