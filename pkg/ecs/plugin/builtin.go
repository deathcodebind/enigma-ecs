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
// 可配置插件示例：LogPlugin（仅用于演示 Builder 模式）
// ============================================================================
//
// 注意：实际的日志系统是框架内置的，不需要插件化
// LogPlugin 仅作为演示 Builder 模式的用法示例
// 框架的日志功能直接通过 app.EnableDebugLog() 和 pkg/log 包访问
// 不建议用户创建自己的 LogPlugin

// LogLevel 日志级别
type LogLevel int

const (
	LogLevelTrace LogLevel = iota
	LogLevelDebug
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// LogPlugin 日志插件示例（仅供参考，实际日志系统是内置的）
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
	// 这只是一个演示，实际日志系统是框架内置的
	// 使用 app.EnableDebugLog() 启用框架日志诊断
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
// 可配置插件示例：SchedulePlugin（仅用于演示 Builder 模式）
// ============================================================================
//
// 注意：调度系统是框架内置的，不需要插件化
// SchedulePlugin 仅作为演示 Builder 模式链式调用的用法示例
// 实际的调度配置通过 UpdateLoopConfig 直接设置

// SchedulePlugin 调度系统插件示例
type SchedulePlugin struct {
	targetFPS     int
	fixedTimeStep bool
	maxDeltaTime  time.Duration
}

// Build 实现 Plugin 接口
func (sp SchedulePlugin) Build(app PluginContext) {
	_ = app.GetBuilder()
	// 这是一个演示，实际的调度是通过 UpdateLoopConfig 配置的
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
//
// 设计原则：
// - 事件系统、日志系统等框架基础设施始终内置，不需插件化
// - 只有可选的、独立的功能才适合插件化（如 TimePlugin）
func CorePlugins() Plugins {
	return NewPlugins(
		TimePlugin{}, // 唯一可插件化的核心功能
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
// 包含运行基本应用所需的所有可选插件
// 注意：事件系统、日志系统等是内置的，不在此处
func DefaultPlugins() Plugins {
	return NewPlugins(
		CorePlugins(),
	)
}

// MinimalPlugins 返回最小插件集合
// 仅包含运行应用的绝对必要插件
// 注意：事件系统和日志系统无论如何都是内置的，不需插件
func MinimalPlugins() Plugins {
	return NewPlugins(
		// 最小集合为空，所有框架基础设施都是内置的
	)
}
