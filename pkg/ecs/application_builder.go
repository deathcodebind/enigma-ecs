package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
	"sync"
	"time"
)

// ApplicationBuilder 用于构建 Application 实例
type ApplicationBuilder struct {
	app              *Application
	systems          map[string][]system.System // stage name -> systems
	updateLoopConfig *UpdateLoopConfig
	plugins          plugin.Plugins // 插件列表
	
	// 细粒度锁：分离不同资源的锁
	systemsMu sync.Mutex // 保护 systems map
	configMu  sync.RWMutex // 保护 updateLoopConfig（读多写少）
}

// UpdateLoopConfig 配置 update 循环
type UpdateLoopConfig struct {
	TargetFPS      int           // 目标帧率（0表示无限制）
	MaxDeltaTime   time.Duration // 最大帧时间
	UseFixedUpdate bool          // 是否使用固定时间步长
}

// DefaultUpdateLoopConfig 返回默认的 update 循环配置
func DefaultUpdateLoopConfig() *UpdateLoopConfig {
	return &UpdateLoopConfig{
		TargetFPS:      60,
		MaxDeltaTime:   100 * time.Millisecond,
		UseFixedUpdate: false,
	}
}

// NewApplicationBuilder 创建一个新的应用构建器
func NewApplicationBuilder() *ApplicationBuilder {
	return &ApplicationBuilder{
		app:              NewApplication(),
		systems:          make(map[string][]system.System),
		updateLoopConfig: DefaultUpdateLoopConfig(),
	}
}

// AddSystem 添加一个系统到指定的 stage
func (ab *ApplicationBuilder) AddSystem(stageName string, sys system.System) *ApplicationBuilder {
	ab.systemsMu.Lock()
	defer ab.systemsMu.Unlock()
	ab.systems[stageName] = append(ab.systems[stageName], sys)
	return ab
}

// AddSystems 添加多个系统到指定的 stage
func (ab *ApplicationBuilder) AddSystems(stageName string, syss ...system.System) *ApplicationBuilder {
	ab.systemsMu.Lock()
	defer ab.systemsMu.Unlock()
	ab.systems[stageName] = append(ab.systems[stageName], syss...)
	return ab
}

// SetUpdateLoopConfig 设置 update 循环配置
func (ab *ApplicationBuilder) SetUpdateLoopConfig(config *UpdateLoopConfig) *ApplicationBuilder {
	ab.configMu.Lock()
	defer ab.configMu.Unlock()
	ab.updateLoopConfig = config
	return ab
}

// SetTargetFPS 设置目标帧率
func (ab *ApplicationBuilder) SetTargetFPS(fps int) *ApplicationBuilder {
	ab.configMu.Lock()
	defer ab.configMu.Unlock()
	ab.updateLoopConfig.TargetFPS = fps
	return ab
}

// EnableDebugLog 启用框架调试日志（链式调用）
// level 可以是 log.LevelTrace, log.LevelDebug, log.LevelInfo 等
func (ab *ApplicationBuilder) EnableDebugLog(level log.Level) *ApplicationBuilder {
	ab.app.EnableDebugLog(level)
	return ab
}

// DisableDebugLog 禁用框架调试日志（链式调用）
func (ab *ApplicationBuilder) DisableDebugLog() *ApplicationBuilder {
	ab.app.DisableDebugLog()
	return ab
}

// AddPlugin 添加插件到应用
func (ab *ApplicationBuilder) AddPlugin(p plugin.Plugin) *ApplicationBuilder {
	ab.plugins.Add(p)
	return ab
}

// AddPlugins 添加多个插件到应用
func (ab *ApplicationBuilder) AddPlugins(plugins ...plugin.Plugin) *ApplicationBuilder {
	ab.plugins.AddAll(plugins...)
	return ab
}

// GetApplication 获取底层的 Application 实例
func (ab *ApplicationBuilder) GetApplication() *Application {
	return ab.app
}

// GetBuilder 实现 PluginContext 接口
func (ab *ApplicationBuilder) GetBuilder() interface{} {
	return ab
}

// Build 构建应用，配置所有注册的 stage
func (ab *ApplicationBuilder) Build() *Application {
	// 1. 先构建所有插件
	log.Debug("ecs.builder", "Building plugins", "count", len(ab.plugins))
	ab.plugins.Build(ab)

	// 2. 构建应用，配置所有注册的 stage
	// 构建时需要同时访问 systems 和 config，所以都要加锁
	ab.systemsMu.Lock()
	defer ab.systemsMu.Unlock()
	ab.configMu.RLock()
	defer ab.configMu.RUnlock()

	log.Debug("ecs.builder", "Building application")

	// 为每个注册的 stage 添加所有系统
	for stageName, syss := range ab.systems {
		log.Debug("ecs.builder", "Registering stage", "stage", stageName, "systemCount", len(syss))
		stage := ab.app.RegisterStage(stageName)
		for _, sys := range syss {
			stage.AddSystem(sys)
		}
	}

	log.Info("ecs.builder", "Application built successfully", "stageCount", len(ab.systems))
	return ab.app
}

// Run 构建并运行应用，基于 AppExit 事件进行退出
func (ab *ApplicationBuilder) Run() error {
	log.Info("ecs.app", "Starting application")
	app := ab.Build()

	// 运行启动 stage
	startupStage := app.dispatcher.GetStage(StartupStageName)
	if startupStage != nil {
		log.Info("ecs.app", "Running startup stage")
		app.dispatcher.UpdateWithStageName(StartupStageName)
	}

	// 获取 AppExit 事件的通道
	exitChan := app.GetAppExitChannel()
	reader := app.GetEventReader()

	// 运行 update 循环
	frameTime := time.Duration(0)
	if ab.updateLoopConfig.TargetFPS > 0 {
		frameTime = time.Second / time.Duration(ab.updateLoopConfig.TargetFPS)
	}

	ticker := time.NewTicker(frameTime)
	defer ticker.Stop()

	log.Info("ecs.app", "Entering main loop", "targetFPS", ab.updateLoopConfig.TargetFPS)

	for {
		select {
		case <-exitChan:
			// 收到退出信号，停止运行
			log.Info("ecs.app", "Received exit signal, shutting down")
			return nil

		case <-ticker.C:
			// 更新时间资源（如果使用了 TimePlugin）
			time := app.GetTime()
			if time != nil {
				time.Update()
				SetResource(app, *time)
			}
			
			// 优先检查内置事件（AppExit），确保最高优先级
			if reader != nil {
				for {
					evt, ok := reader.Read()
					if !ok {
						break
					}
					switch evt.(type) {
					case *AppExit, AppExit:
						log.Info("ecs.app", "Received AppExit event, shutting down")
						app.Exit()
						return nil
					}
				}
			}

			// 执行 update stage
			updateStage := app.dispatcher.GetStage(UpdateStageName)
			if updateStage != nil {
				log.Trace("ecs.app", "Running update stage")
				app.dispatcher.UpdateWithStageName(UpdateStageName)
			}

			// 处理存储的事件
			app.ProcessStoredEvents()
		}
	}
}

const (
	// StartupStageName 启动 stage 名称
	StartupStageName = "startup"
	// UpdateStageName 更新 stage 名称
	UpdateStageName = "update"
)
