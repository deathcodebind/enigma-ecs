package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
)

// DefaultPlugins 返回默认插件集合
// 包含运行 ECS 应用所需的所有核心插件
//
// 插件执行顺序（从小到大）：
// 1. ComponentRegistryPlugin (Order=10) - 注册所有组件类型
// 2. WindowPlugin (Order=20) - 初始化窗口资源
// 3. TimePlugin (Order=30) - 提供时间资源
// 4. RenderPlugin (Order=40) - 使用窗口初始化渲染系统
// 5. AppExitHandlerPlugin (Order=50) - 处理应用退出事件
//
// 这个顺序确保了：
// - 组件类型在资源初始化之前注册
// - 窗口在渲染系统之前初始化
// - 所有插件可以在 Build 时访问之前插件注册的资源
func DefaultPlugins() interface{} {
	plugins := NewOrderedPlugins(
		OrderedPlugin{
			Plugin: NewComponentRegistryPlugin(),
			Order:  OrderComponentRegistry,
		},
		OrderedPlugin{
			Plugin: &WindowPlugin{},
			Order:  OrderWindow,
		},
		OrderedPlugin{
			Plugin: TimePlugin{},
			Order:  OrderTime,
		},
		OrderedPlugin{
			Plugin: NewRenderPlugin().Build(),
			Order:  OrderRender,
		},
		OrderedPlugin{
			Plugin: AppExitHandlerPlugin{},
			Order:  OrderAppLifecycle,
		},
	)
	return plugins
}

// DefaultCorePlugins 返回不包含图形系统的默认插件组合
// 适用于早期或无窗口示例
func DefaultCorePlugins() interface{} {
	plugs := NewOrderedPlugins(
		OrderedPlugin{
			Plugin: NewComponentRegistryPlugin(),
			Order:  OrderComponentRegistry,
		},
		OrderedPlugin{
			Plugin: TimePlugin{},
			Order:  OrderTime,
		},
		OrderedPlugin{
			Plugin: AppExitHandlerPlugin{},
			Order:  OrderAppLifecycle,
		},
	)
	return plugs
}

// MinimalPlugins 返回最小插件集合
// 仅包含绝对必要的插件
func MinimalPlugins() plugin.Plugins {
	return plugin.NewPlugins(
		// 目前最小集合为空，所有功能都是可选的
	)
}
