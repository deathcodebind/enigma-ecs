package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/store"
)

// ComponentRegistryPlugin 负责注册所有必需的组件类型
// 这个插件应该在应用启动时早期被添加
// 它避免了用户需要手动在主函数中注册每个组件的需要
type ComponentRegistryPlugin struct {
	// 可选：注册特定的组件集合
	// 如果为空，则注册所有默认组件
	registrations []func()
}

// NewComponentRegistryPlugin 创建一个新的组件注册插件，使用默认组件集
func NewComponentRegistryPlugin() *ComponentRegistryPlugin {
	return &ComponentRegistryPlugin{
		registrations: getDefaultComponentRegistrations(),
	}
}

// NewComponentRegistryPluginWithCustom 创建一个自定义的组件注册插件
func NewComponentRegistryPluginWithCustom(registrations ...func()) *ComponentRegistryPlugin {
	if len(registrations) == 0 {
		return NewComponentRegistryPlugin()
	}
	return &ComponentRegistryPlugin{
		registrations: registrations,
	}
}

// Build 实现 Plugin 接口
func (crp *ComponentRegistryPlugin) Build(app plugin.PluginContext) {
	if crp == nil || crp.registrations == nil {
		return
	}

	// 执行所有注册函数
	for _, reg := range crp.registrations {
		if reg != nil {
			reg()
		}
	}
}

// getDefaultComponentRegistrations 返回所有默认组件的注册函数
func getDefaultComponentRegistrations() []func() {
	return []func(){
		// 基础变换组件
		func() { store.Register[Transform]() },

		// 相机组件
		func() { store.Register[Camera]() },
		func() { store.Register[Projection]() },
		func() { store.Register[ViewProjection]() },

		// 渲染组件
		func() { store.Register[Material]() },
		func() { store.Register[Mesh]() },
	}
}

// WithComponent 添加额外的组件注册
// 返回修改后的插件以支持链式调用
func (crp *ComponentRegistryPlugin) WithComponent(registrations ...func()) *ComponentRegistryPlugin {
	if crp == nil {
		return nil
	}
	crp.registrations = append(crp.registrations, registrations...)
	return crp
}
