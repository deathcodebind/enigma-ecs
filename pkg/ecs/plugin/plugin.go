package plugin

// Plugin 是所有插件必须实现的接口
// 插件可以向应用中注册系统、资源、组件等
type Plugin interface {
	// Build 配置应用
	// 在这里可以注册系统、资源、事件监听器等
	Build(app PluginContext)
}

// PluginContext 提供给插件用于配置应用的上下文
// 这是对 ApplicationBuilder 的抽象，避免插件直接依赖具体实现
type PluginContext interface {
	// GetBuilder 返回底层的 ApplicationBuilder
	// 插件可以使用它来注册系统、资源等
	GetBuilder() interface{}
}

// Plugins 是一个插件集合，本质是 Plugin 数组
// 它本身也实现了 Plugin 接口，支持组合模式
type Plugins []Plugin

// Build 实现 Plugin 接口
// 遍历并构建所有子插件
func (ps Plugins) Build(app PluginContext) {
	for _, p := range ps {
		p.Build(app)
	}
}

// Add 添加插件到集合
func (ps *Plugins) Add(plugin Plugin) {
	*ps = append(*ps, plugin)
}

// AddAll 添加多个插件到集合
func (ps *Plugins) AddAll(plugins ...Plugin) {
	*ps = append(*ps, plugins...)
}

// PluginFunc 函数式插件，允许使用函数作为插件
type PluginFunc func(app PluginContext)

// Build 实现 Plugin 接口
func (f PluginFunc) Build(app PluginContext) {
	f(app)
}

// NewPlugins 创建新的插件集合
func NewPlugins(plugins ...Plugin) Plugins {
	return Plugins(plugins)
}

// PluginBuilder 插件构建器接口
// 用于创建可配置的插件，支持链式调用配置参数
// 不需要配置的插件可以直接实现 Plugin 接口，无需使用 Builder
type PluginBuilder interface {
	// Build 构建并返回配置好的插件
	Build() Plugin
}
