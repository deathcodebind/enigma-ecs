package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/plugin"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// RenderInstance 是单例资源，代表 wgpu 全局实例
type RenderInstance struct {
	instance *wgpu.Instance
}

// NewRenderInstance 创建渲染实例
func NewRenderInstance(instance *wgpu.Instance) *RenderInstance {
	return &RenderInstance{instance: instance}
}

// GetInstance 获取底层 wgpu 实例
func (ri *RenderInstance) GetInstance() *wgpu.Instance {
	return ri.instance
}

// =========== RenderAdapter ===========

// RenderAdapter 是单例资源，代表选定的 GPU 适配器
type RenderAdapter struct {
	adapter *wgpu.Adapter
	props   *wgpu.AdapterProperties
}

// NewRenderAdapter 创建渲染适配器
func NewRenderAdapter(adapter *wgpu.Adapter) *RenderAdapter {
	props := adapter.GetProperties()
	return &RenderAdapter{
		adapter: adapter,
		props:    &props,
	}
}

// GetAdapter 获取底层 wgpu 适配器
func (ra *RenderAdapter) GetAdapter() *wgpu.Adapter {
	return ra.adapter
}

// GetInfo 获取适配器信息（只读）
func (ra *RenderAdapter) GetProperties() *wgpu.AdapterProperties {
	return ra.props
}

// =========== RenderPlugin ===========

// RenderPlugin 负责初始化所有渲染资源
// 在 Startup 阶段创建 RenderDevice 和 RenderQueue
type RenderPlugin struct{}

// Build 实现 Plugin 接口
func (rp *RenderPlugin) Build(app plugin.PluginContext) {
	builder, ok := app.GetBuilder().(*ApplicationBuilder)
	if !ok {
		return
	}

	application := builder.GetApplication()

	// 预先注册所有渲染资源类型（在 Build 时）
	// 这样资源类型就全局可见，SetResource 可以在任何地方调用
	log.Debug("ecs.render", "Pre-registering render resource types")
	RegisterResource[*RenderAdapter](application)
	RegisterResource[*RenderDevice](application)
	RegisterResource[*RenderSurface](application)

	// 在 Startup 阶段初始化所有渲染资源
	// 使用 RegisterSys 以支持系统排序，并在 Startup 之前执行
	_ = application.RegisterSys(system.SystemFunc(func(commands *command.Commands) {
		log.Info("ecs.render", "RenderPlugin Startup system executing", "tick", application.GetCurrentTick())
		currentTick := application.GetCurrentTick()

		// 1. 获取窗口和已初始化的 wgpu 实例/表面
		window, windowOk := GetResource[*Window](application)
		if !windowOk {
			log.Error("ecs.render", "Window resource not found, cannot initialize render plugin")
			return
		}

		// 2. 创建或获取 wgpu 实例和表面
		instance := window.GetInstance()
		surface := window.GetSurface()

		if instance == nil || surface == nil {
			log.Error("ecs.render", "Window instance or surface not available")
			return
		}

		// 3. 请求适配器
		requestAdapterOptions := &wgpu.RequestAdapterOptions{
			CompatibleSurface: surface,
		}

		adapter, err := instance.RequestAdapter(requestAdapterOptions)
		if err != nil || adapter == nil {
			log.Error("ecs.render", "Failed to request adapter", "error", err)
			return
		}

		log.Info("ecs.render", "Adapter selected", "name", adapter.GetProperties().Name)

		// 4. 请求设备和队列
		deviceDescriptor := &wgpu.DeviceDescriptor{
			Label: "Main RenderDevice",
		}

		device, err := adapter.RequestDevice(deviceDescriptor)
		if err != nil || device == nil {
			log.Error("ecs.render", "Failed to request device", "error", err)
			return
		}

		queue := device.GetQueue()
		if queue == nil {
			log.Error("ecs.render", "Failed to get device queue")
			return
		}

		log.Info("ecs.render", "GPU device created successfully")

		// 5. 创建并注册渲染资源

		// 5.1 RenderInstance
		renderInstance := NewRenderInstance(instance)
		RegisterResource[*RenderInstance](application)
		SetResource(application, renderInstance)
		log.Debug("ecs.render", "RenderInstance registered")

		// 5.2 RenderAdapter
		renderAdapter := NewRenderAdapter(adapter)
		RegisterResource[*RenderAdapter](application)
		SetResource(application, renderAdapter)
		log.Debug("ecs.render", "RenderAdapter registered")

		// 5.3 RenderDevice
		renderDevice := NewRenderDevice(device, currentTick)
		RegisterResource[*RenderDevice](application)
		SetResource(application, renderDevice)
		log.Debug("ecs.render", "RenderDevice registered")

		// 5.4 RenderQueue
		renderQueue := NewRenderQueue(queue, currentTick)
		RegisterResource[*RenderQueue](application)
		SetResource(application, renderQueue)
		log.Debug("ecs.render", "RenderQueue registered")

		log.Info("ecs.render", "Render plugin initialized successfully")
	})).RunBefore("stage:" + StartupStageName)

	// 在 Render 阶段处理队列操作
	// 注意：这里需要在运行时获取队列资源
	_ = application.RegisterSys(system.SystemFunc(func(commands *command.Commands) {
		queue, ok := GetResource[*RenderQueue](application)
		if !ok {
			return
		}

		// 非阻塞地处理所有待处理的操作
		for {
			select {
			case event, ok := <-queue.GetOperationsChannel():
				if !ok {
					return
				}
				queue.ProcessOperation(event)
			default:
				return
			}
		}
	})).InStage(RenderStageName)
}

// =========== 便利函数 ===========

// GetRenderContext 获取所有渲染资源（如果需要在系统中一起使用）
func GetRenderContext(app *Application) (*RenderContextBundle, bool) {
	device, deviceOk := GetResource[*RenderDevice](app)
	queue, queueOk := GetResource[*RenderQueue](app)
	adapter, adapterOk := GetResource[*RenderAdapter](app)
	instance, instanceOk := GetResource[*RenderInstance](app)

	if !deviceOk || !queueOk || !adapterOk || !instanceOk {
		return nil, false
	}

	return &RenderContextBundle{
		Device:   device,
		Queue:    queue,
		Adapter:  adapter,
		Instance: instance,
	}, true
}

// RenderContextBundle 聚合所有渲染资源
type RenderContextBundle struct {
	Device   *RenderDevice
	Queue    *RenderQueue
	Adapter  *RenderAdapter
	Instance *RenderInstance
}

// IsReady 检查所有渲染资源是否已准备就绪
func (rcb *RenderContextBundle) IsReady() bool {
	return rcb != nil &&
		rcb.Device != nil && rcb.Device.IsInitialized() &&
		rcb.Queue != nil && rcb.Queue.IsInitialized() &&
		rcb.Adapter != nil &&
		rcb.Instance != nil
}

// =========== 日志 ===========

// 使用项目的日志系统
