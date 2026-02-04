package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
	"sort"
)

// PluginOrder 定义插件的执行顺序
// 数字越小，优先级越高（越先执行）
type PluginOrder int

const (
	// 核心插件 - 必须最先执行
	OrderCore PluginOrder = 0

	// 组件和资源注册 - 在其他插件之前
	OrderComponentRegistry PluginOrder = 10

	// 窗口初始化 - 必须在渲染插件之前
	OrderWindow PluginOrder = 20

	// 时间系统
	OrderTime PluginOrder = 30

	// 渲染系统 - 依赖窗口
	OrderRender PluginOrder = 40

	// 应用生命周期处理
	OrderAppLifecycle PluginOrder = 50

	// 用户插件 - 最后执行
	OrderUser PluginOrder = 100
)

// OrderedPlugin 将插件与其执行顺序关联
type OrderedPlugin struct {
	Plugin plugin.Plugin
	Order  PluginOrder
}

// OrderedPlugins 是一个有序的插件集合
type OrderedPlugins []OrderedPlugin

// Build 按顺序构建所有插件
func (ops OrderedPlugins) Build(app plugin.PluginContext) {
	// 按 Order 从小到大排序
	sort.Slice(ops, func(i, j int) bool {
		return ops[i].Order < ops[j].Order
	})

	// 按顺序执行每个插件的 Build
	for _, op := range ops {
		op.Plugin.Build(app)
	}
}

// NewOrderedPlugins 创建一个新的有序插件集合
func NewOrderedPlugins(plugins ...OrderedPlugin) OrderedPlugins {
	return OrderedPlugins(plugins)
}

// Add 添加一个插件到集合
func (ops *OrderedPlugins) Add(p plugin.Plugin, order PluginOrder) {
	*ops = append(*ops, OrderedPlugin{
		Plugin: p,
		Order:  order,
	})
}

// AddWithOrder 使用指定顺序添加插件
func (ops *OrderedPlugins) AddWithOrder(plugins ...OrderedPlugin) {
	*ops = append(*ops, plugins...)
}
