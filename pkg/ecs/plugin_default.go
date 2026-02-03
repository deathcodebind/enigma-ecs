package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
)

// DefaultPlugins 返回默认插件集合
// 包含运行 ECS 应用所需的所有核心插件
func DefaultPlugins() plugin.Plugins {
	return plugin.NewPlugins(
		TimePlugin{},
		// 未来可以添加更多默认插件：
		// EventPlugin{},
		// LogPlugin{},
	)
}

// MinimalPlugins 返回最小插件集合
// 仅包含绝对必要的插件
func MinimalPlugins() plugin.Plugins {
	return plugin.NewPlugins(
		// 目前最小集合为空，所有功能都是可选的
	)
}
