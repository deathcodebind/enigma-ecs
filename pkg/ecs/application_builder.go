package ecs

import (
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/resource"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
	"github.com/go-gl/glfw/v3.3/glfw"
	"runtime"
	"sync"
)

// ApplicationBuilder 用于构建 Application 实例
type ApplicationBuilder struct {
	app     *Application
	systems map[string][]system.System // stage name -> systems
	plugins plugin.Plugins // 普通插件列表
	orderedPlugins OrderedPlugins // 有序插件列表
	useOrderedPlugins bool // 是否使用有序插件
	
	// 细粒度锁：分离不同资源的锁
	systemsMu             sync.Mutex // 保护 systems map
	windowInitializers    []func() error // 窗口初始化函数（在主线程中调用）
	windowInitializersMu  sync.Mutex // 保护 windowInitializers
}

// NewApplicationBuilder 创建一个新的应用构建器
func NewApplicationBuilder() *ApplicationBuilder {
	return &ApplicationBuilder{
		app:     NewApplication(),
		systems: make(map[string][]system.System),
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
// 支持添加：
// - 单个 Plugin
// - OrderedPlugins（有序插件集合）
func (ab *ApplicationBuilder) AddPlugins(plugins ...interface{}) *ApplicationBuilder {
	for _, p := range plugins {
		switch pt := p.(type) {
		case plugin.Plugin:
			ab.plugins.Add(pt)
		case OrderedPlugins:
			// 如果已经有插件，需要转换为有序插件集合
			if len(ab.plugins) > 0 {
				log.Warn("ecs.builder", "Adding ordered plugins after regular plugins - order may not be preserved")
			}
			// 替换为有序插件
			ab.orderedPlugins = append(ab.orderedPlugins, pt...)
			ab.useOrderedPlugins = true
		case OrderedPlugin:
			ab.orderedPlugins = append(ab.orderedPlugins, pt)
			ab.useOrderedPlugins = true
		}
	}
	return ab
}

// GetApplication 获取底层的 Application 实例
func (ab *ApplicationBuilder) GetApplication() *Application {
	return ab.app
}

// SetRunner 设置自定义的应用运行器（推荐通过 Builder 配置）
func (ab *ApplicationBuilder) SetRunner(runner AppRunner) *ApplicationBuilder {
	ab.app.setRunner(runner)
	return ab
}

// WithWindowConfig 设置窗口配置（链式调用）
func (ab *ApplicationBuilder) WithWindowConfig(cfg WindowConfig) *ApplicationBuilder {
	ab.app.SetWindowConfig(cfg)
	return ab
}

// RegisterWindowInitializer 注册一个窗口初始化函数
// 这个函数将在主线程中被调用（在 Startup 之前）
func (ab *ApplicationBuilder) RegisterWindowInitializer(initializer func() error) *ApplicationBuilder {
	ab.windowInitializersMu.Lock()
	defer ab.windowInitializersMu.Unlock()
	ab.windowInitializers = append(ab.windowInitializers, initializer)
	return ab
}

// GetBuilder 实现 PluginContext 接口
func (ab *ApplicationBuilder) GetBuilder() interface{} {
	return ab
}

// Build 构建应用，配置所有注册的 stage
func (ab *ApplicationBuilder) Build() *Application {
	// 1. 先构建所有插件（按顺序）
	log.Debug("ecs.builder", "Building plugins")
	
	if ab.useOrderedPlugins {
		// 使用有序插件构建
		log.Debug("ecs.builder", "Building ordered plugins", "count", len(ab.orderedPlugins))
		ab.orderedPlugins.Build(ab)
	} else {
		// 使用普通插件构建
		log.Debug("ecs.builder", "Building regular plugins", "count", len(ab.plugins))
		ab.plugins.Build(ab)
	}

	// 2. 构建应用，配置所有注册的 stage
	ab.systemsMu.Lock()
	defer ab.systemsMu.Unlock()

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

// Run 构建应用并使用设置的运行器执行
// 如果没有设置自定义运行器，使用默认运行器
func (ab *ApplicationBuilder) Run() error {
	log.Info("ecs.app", "Starting application")
	app := ab.Build()

	// 获取或使用默认运行器
	runner := app.getRunner()
	if runner == nil {
		runner = newDefaultRunner()
	}

	log.Info("ecs.app", "Running application with custom runner")
	return runner(app)
}

// newDefaultRunner 返回默认的应用运行器
// 默认运行器在主线程执行（macOS 要求），执行 Startup 阶段，然后持续执行 Update 和 Render 阶段直到退出
func newDefaultRunner() AppRunner {
	return func(app *Application) error {
		log.Info("ecs.app", "Starting runner function")

		// 将主 goroutine 锁定到主线程（macOS 和某些平台要求）
		// 这个锁定在整个应用生命周期内保持
		log.Info("ecs.app", "Locking to OS thread")
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		// 仅在 Window 资源类型已注册时初始化窗口
		if resource.GlobalGetID[*Window]() != 0 {
			log.Info("ecs.app", "Initializing window on main thread")
			// 在主线程中初始化窗口（GLFW 要求）
			cfg, _ := app.GetWindowConfig()
			log.Info("ecs.app", "Creating GLFW window", "width", cfg.Width, "height", cfg.Height)
			window, err := createGLFWWindow(cfg)
			if err != nil {
				log.Error("ecs.app", "Failed to initialize window", "error", err)
				return err
			}
			
			// Window 资源类型已经在 WindowPlugin.Build() 时预先注册
			// 这里只需要设置资源值即可
			log.Info("ecs.app", "Setting window resource", "tick", app.GetCurrentTick())
			app.window = window
			ok := SetResource(app, window)
			log.Info("ecs.app", "Window SetResource returned", "ok", ok, "tick", app.GetCurrentTick())
			
			// 验证资源已设置
			_, hasWindow := GetResource[*Window](app)
			log.Info("ecs.app", "Window resource initialized", "found", hasWindow)
		}

		log.Info("ecs.app", "Running startup stage", "tick", app.GetCurrentTick())
		
		// 在执行 Startup 前验证窗口资源
		_, hasWindowBefore := GetResource[*Window](app)
		log.Info("ecs.app", "Before Startup stage", "window_found", hasWindowBefore, "tick", app.GetCurrentTick())
		
		app.UpdateStage(StartupStageName)
		
		// 在执行 Startup 后验证窗口资源
		_, hasWindowAfter := GetResource[*Window](app)
		log.Info("ecs.app", "After Startup stage", "window_found", hasWindowAfter, "tick", app.GetCurrentTick())

		log.Info("ecs.app", "Entering main loop")

		for {
			select {
			case <-app.GetAppExitChannel():
				log.Info("ecs.app", "Received exit signal, shutting down")
				return nil
			default:
				// 轮询窗口事件（必须在主线程）
				if app.window != nil {
					glfw.PollEvents()
					if app.window.ShouldClose() {
					log.Info("ecs.app", "Window requested close")
					app.Exit()
					return nil
					}
				}

				// 更新时间资源（如果使用了 TimePlugin）
				t := app.GetTime()
				if t != nil {
					t.Update()
					SetResource(app, *t)
				}

				// 检查内置事件（AppExit）
				reader := app.GetEventReader()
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

				// 执行完整的 update 循环（所有 stage）
				// Tick 保持不变直到 PostUpdate 完成
				app.UpdateStage(PreUpdateStageName)
				app.UpdateStage(UpdateStageName)
				app.UpdateStage(PostUpdateStageName)
				// PostUpdate 后推进到下一个 tick，然后执行 render stages
				app.UpdateStageAndAdvanceTick(RenderExtractStageName, true)
				app.UpdateStage(RenderPrepareStageName)
				app.UpdateStage(RenderQueueStageName)
				app.UpdateStage(RenderStageName)
				app.UpdateStage(PostRenderStageName)
				app.UpdateStage(LastStageName)

				// 处理存储的事件
				app.ProcessStoredEvents()
			}
		}
	}
}
