package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
)

// DefaultPlugins 返回默认插件集合
// 包含运行 ECS 应用所需的所有核心插件
//
// 设计原则：
// - 事件系统和日志系统是框架的核心基础设施，始终内置不需插件化
//   * 事件系统：所有系统都依赖，是系统通信的核心机制
//   * 日志系统：框架级诊断工具，频繁使用，插件化徒增复杂度
// - 只有可选的、独立的功能（如 TimePlugin）适合插件化
func DefaultPlugins() plugin.Plugins {
	return plugin.NewPlugins(
		TimePlugin{}, // 唯一可插件化的核心功能
	)
}

// MinimalPlugins 返回最小插件集合
// 仅包含绝对必要的插件
func MinimalPlugins() plugin.Plugins {
	return plugin.NewPlugins(
		// 目前最小集合为空，所有功能都是可选的
	)
}
