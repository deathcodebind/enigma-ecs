package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"fmt"
)

// ============================================================================
// 简单插件示例：直接实现 Plugin 接口（无需配置）
// ============================================================================

// SimplePlugin 简单插件，不需要配置
type SimplePlugin struct{}

func (sp SimplePlugin) Build(app plugin.PluginContext) {
	builder := app.GetBuilder().(*ecs.ApplicationBuilder)
	builder.AddSystem("Startup", system.SystemFunc(func(commands *command.Commands) {
		fmt.Println("[SimplePlugin] Initialized (no configuration needed)")
	}))
}

// ============================================================================
// 可配置插件示例：使用 Builder 模式
// ============================================================================

// LogPlugin 日志插件（内部结构）
type LogPlugin struct {
	prefix  string
	verbose bool
}

func (lp LogPlugin) Build(app plugin.PluginContext) {
	builder := app.GetBuilder().(*ecs.ApplicationBuilder)
	
	builder.AddSystem("Startup", system.SystemFunc(func(commands *command.Commands) {
		if lp.verbose {
			fmt.Printf("[%s] Log plugin initialized (verbose mode)\n", lp.prefix)
		} else {
			fmt.Printf("[%s] Log plugin initialized\n", lp.prefix)
		}
	}))
}

// LogPluginBuilder 日志插件构建器
type LogPluginBuilder struct {
	plugin LogPlugin
}

// NewLogPlugin 创建日志插件构建器，设置默认值
func NewLogPlugin() *LogPluginBuilder {
	return &LogPluginBuilder{
		plugin: LogPlugin{
			prefix:  "App",
			verbose: false,
		},
	}
}

// WithPrefix 设置日志前缀（链式调用）
func (lpb *LogPluginBuilder) WithPrefix(prefix string) *LogPluginBuilder {
	lpb.plugin.prefix = prefix
	return lpb
}

// WithVerbose 设置详细模式（链式调用）
func (lpb *LogPluginBuilder) WithVerbose(verbose bool) *LogPluginBuilder {
	lpb.plugin.verbose = verbose
	return lpb
}

// Build 构建插件
func (lpb *LogPluginBuilder) Build() plugin.Plugin {
	return lpb.plugin
}

// ============================================================================
// 另一个可配置插件：StatsPlugin
// ============================================================================

// StatsPlugin 统计插件
type StatsPlugin struct {
	frameCount int
	interval   int
	maxFrames  int
}

func (sp *StatsPlugin) Build(app plugin.PluginContext) {
	builder := app.GetBuilder().(*ecs.ApplicationBuilder)
	appRef := builder.GetApplication()
	
	builder.AddSystem("Update", system.SystemFunc(func(commands *command.Commands) {
		sp.frameCount++
		if sp.frameCount%sp.interval == 0 {
			fmt.Printf("[Stats] Frame: %d/%d\n", sp.frameCount, sp.maxFrames)
		}
		
		if sp.frameCount >= sp.maxFrames {
			exitEvent := &ecs.AppExit{ExitCode: 0, Reason: "completed"}
			exitEvent.Emit(appRef)
		}
	}))
}

// StatsPluginBuilder 统计插件构建器
type StatsPluginBuilder struct {
	plugin StatsPlugin
}

// NewStatsPlugin 创建统计插件构建器，设置默认值
func NewStatsPlugin() *StatsPluginBuilder {
	return &StatsPluginBuilder{
		plugin: StatsPlugin{
			interval:  60,
			maxFrames: 120,
		},
	}
}

// WithInterval 设置报告间隔（链式调用）
func (spb *StatsPluginBuilder) WithInterval(interval int) *StatsPluginBuilder {
	spb.plugin.interval = interval
	return spb
}

// WithMaxFrames 设置最大帧数（链式调用）
func (spb *StatsPluginBuilder) WithMaxFrames(maxFrames int) *StatsPluginBuilder {
	spb.plugin.maxFrames = maxFrames
	return spb
}

// Build 构建插件
func (spb *StatsPluginBuilder) Build() plugin.Plugin {
	return &spb.plugin
}

func main() {
	fmt.Println("=== Plugin System Example ===")
	fmt.Println()
	
	// 演示1：简单插件（直接使用，无需配置）
	fmt.Println("Example 1: Simple plugin (no configuration)")
	app1 := ecs.NewApplicationBuilder().
		AddPlugin(SimplePlugin{}). // 直接插入
		SetTargetFPS(60).
		Build()
	
	// 演示2：可配置插件（使用 Builder 模式）
	fmt.Println("\nExample 2: Configurable plugin (with builder)")
	app2 := ecs.NewApplicationBuilder().
		AddPlugin(
			NewLogPlugin().
				WithPrefix("MyApp").
				WithVerbose(true).
				Build(), // 通过 Builder 配置
		).
		AddPlugin(
			NewStatsPlugin().
				WithInterval(30).
				WithMaxFrames(60).
				Build(), // 链式配置
		).
		SetTargetFPS(60)
	
	fmt.Println("\n--- Running application ---")
	app2.Run()
	
	fmt.Println("\n=== Plugin System Example Complete ===")
	
	_ = app1 // 避免未使用警告
}
