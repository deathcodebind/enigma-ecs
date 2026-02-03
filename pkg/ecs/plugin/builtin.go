package plugin

import (
	"time"
)

// ============================================================================
// 简单插件示例：TimePlugin（无需配置）
// ============================================================================

// TimePlugin 时间系统插件
// 自动注册 Time 资源并添加更新系统
// 这是一个简单插件，不需要配置，直接实现 Plugin 接口
type TimePlugin struct{}

// Build 实现 Plugin 接口
func (tp TimePlugin) Build(app PluginContext) {
	// 获取 ApplicationBuilder
	builder := app.GetBuilder()
	
	// 类型断言获取具体的 ApplicationBuilder
	// 注意：这里需要导入 ecs 包，但为了避免循环依赖
	// 实际使用时建议将 TimePlugin 放在 ecs 包或单独的插件包中
	
	// 这里只是演示插件的基本结构
	// 实际实现会在集成时完成
	_ = builder
}

// ============================================================================
// 可配置插件示例：LogPlugin（使用 Builder 模式）
// ============================================================================

// LogLevel 日志级别
type LogLevel int

const (
	LogLevelTrace LogLevel = iota
	LogLevelDebug
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// LogPlugin 日志插件（内部结构）
type LogPlugin struct {
	prefix  string
	level   LogLevel
	enabled bool
}

// Build 实现 Plugin 接口
func (lp LogPlugin) Build(app PluginContext) {
	if !lp.enabled {
		return
	}
	// 在这里注册日志系统
	_ = app.GetBuilder()
}

// LogPluginBuilder 日志插件构建器
// 提供链式调用的配置接口
type LogPluginBuilder struct {
	plugin LogPlugin
}

// NewLogPlugin 创建日志插件构建器，设置默认值
func NewLogPlugin() *LogPluginBuilder {
	return &LogPluginBuilder{
		plugin: LogPlugin{
			prefix:  "App",
			level:   LogLevelInfo,
			enabled: true,
		},
	}
}

// WithPrefix 设置日志前缀
func (lpb *LogPluginBuilder) WithPrefix(prefix string) *LogPluginBuilder {
	lpb.plugin.prefix = prefix
	return lpb
}

// WithLevel 设置日志级别
func (lpb *LogPluginBuilder) WithLevel(level LogLevel) *LogPluginBuilder {
	lpb.plugin.level = level
	return lpb
}

// Enabled 设置是否启用
func (lpb *LogPluginBuilder) Enabled(enabled bool) *LogPluginBuilder {
	lpb.plugin.enabled = enabled
	return lpb
}

// Build 构建插件
func (lpb *LogPluginBuilder) Build() Plugin {
	return lpb.plugin
}

// ============================================================================
// 可配置插件示例：SchedulePlugin（使用 Builder 模式）
// ============================================================================

// SchedulePlugin 调度系统插件
type SchedulePlugin struct {
	targetFPS     int
	fixedTimeStep bool
	maxDeltaTime  time.Duration
}

// Build 实现 Plugin 接口
func (sp SchedulePlugin) Build(app PluginContext) {
	_ = app.GetBuilder()
	// 配置调度系统
}

// SchedulePluginBuilder 调度插件构建器
type SchedulePluginBuilder struct {
	plugin SchedulePlugin
}

// NewSchedulePlugin 创建调度插件构建器，设置默认值
func NewSchedulePlugin() *SchedulePluginBuilder {
	return &SchedulePluginBuilder{
		plugin: SchedulePlugin{
			targetFPS:     60,
			fixedTimeStep: false,
			maxDeltaTime:  100 * time.Millisecond,
		},
	}
}

// WithTargetFPS 设置目标帧率
func (spb *SchedulePluginBuilder) WithTargetFPS(fps int) *SchedulePluginBuilder {
	spb.plugin.targetFPS = fps
	return spb
}

// WithFixedTimeStep 设置是否使用固定时间步长
func (spb *SchedulePluginBuilder) WithFixedTimeStep(fixed bool) *SchedulePluginBuilder {
	spb.plugin.fixedTimeStep = fixed
	return spb
}

// WithMaxDeltaTime 设置最大帧时间
func (spb *SchedulePluginBuilder) WithMaxDeltaTime(duration time.Duration) *SchedulePluginBuilder {
	spb.plugin.maxDeltaTime = duration
	return spb
}

// Build 构建插件
func (spb *SchedulePluginBuilder) Build() Plugin {
	return spb.plugin
}

// ============================================================================
// 插件集合
// ============================================================================

// CorePlugins 返回核心插件集合
func CorePlugins() Plugins {
	return NewPlugins(
		TimePlugin{}, // 简单插件，直接使用
		// 未来可以添加更多核心插件
		// LogPlugin{},
		// EventPlugin{},
	)
}

// GraphicsPlugins 返回图形相关插件集合（示例）
func GraphicsPlugins() Plugins {
	return NewPlugins(
		// RenderPlugin{},
		// InputPlugin{},
		// WindowPlugin{},
	)
}

// DefaultPlugins 返回默认插件集合
// 包含运行基本应用所需的所有插件
func DefaultPlugins() Plugins {
	return NewPlugins(
		CorePlugins(),
		// 未来可以根据需要添加更多默认插件
	)
}

// MinimalPlugins 返回最小插件集合
// 只包含运行应用的绝对必要插件
func MinimalPlugins() Plugins {
	return NewPlugins(
		// 目前为空，因为核心功能都内置了
		// 未来可能包含最基础的插件
	)
}
