package render

import (
	"sync"
	"sync/atomic"

	"enigma-ecs/pkg/ecs/world"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// RenderDevice 是单例资源，管理 GPU 设备相关的资源创建
// 设计原则：
// 1. 所有创建操作都是线程安全的（由于 wgpu.Device 本身支持并发）
// 2. 限制和功能信息初始化后不再改变
// 3. 使用 atomic.Bool 和 sync.Once 保证初始化安全
type RenderDevice struct {
	// 核心 wgpu 设备（指针本身不变，但可能被多个系统访问）
	device *wgpu.Device

	// 初始化管理
	initOnce      sync.Once
	initialized   atomic.Bool
	initErr       error
	createdAtTick world.Tick

	// 只读设备能力（初始化后不变）
	limits   wgpu.Limits
	features []wgpu.FeatureName

	// 可选：如果 wgpu.Device 的某些操作不是线程安全的
	// 可以在这里添加细粒度的 Mutex
	// 但通常 wgpu 设备创建是线程安全的
}

// NewRenderDevice 创建一个新的渲染设备资源
func NewRenderDevice(device *wgpu.Device, tick world.Tick) *RenderDevice {
	rd := &RenderDevice{
		device:        device,
		createdAtTick: tick,
	}

	// 延迟初始化：在第一次使用时查询设备能力
	rd.initOnce.Do(func() {
		if rd.device != nil {
			rd.limits = rd.device.GetLimits().Limits
			rd.features = rd.device.EnumerateFeatures()
			rd.initialized.Store(true)
		} else {
			rd.initErr = ErrDeviceNotInitialized
		}
	})

	return rd
}

// IsInitialized 检查设备是否已初始化
// 这是线程安全的原子操作
func (rd *RenderDevice) IsInitialized() bool {
	return rd.initialized.Load()
}

// GetLimits 获取设备限制信息（只读，无锁）
func (rd *RenderDevice) GetLimits() wgpu.Limits {
	return rd.limits
}

// GetFeatures 获取设备功能信息（只读，无锁）
func (rd *RenderDevice) GetFeatures() []wgpu.FeatureName {
	return rd.features
}

// CreateBuffer 创建一个 GPU 缓冲区
// 线程安全：wgpu.Device.CreateBuffer 本身是线程安全的
func (rd *RenderDevice) CreateBuffer(desc *wgpu.BufferDescriptor) (*wgpu.Buffer, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateBuffer(desc)
}

// CreateBufferWithData 创建并初始化一个 GPU 缓冲区
// 线程安全：wgpu.Device.CreateBufferInit 本身是线程安全的
func (rd *RenderDevice) CreateBufferWithData(desc *wgpu.BufferInitDescriptor) (*wgpu.Buffer, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateBufferInit(desc)
}

// CreateTexture 创建一个纹理
// 线程安全：wgpu.Device.CreateTexture 本身是线程安全的
func (rd *RenderDevice) CreateTexture(desc *wgpu.TextureDescriptor) (*wgpu.Texture, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateTexture(desc)
}

// CreateRenderPipeline 创建渲染管线
// 线程安全：wgpu.Device.CreateRenderPipeline 本身是线程安全的
func (rd *RenderDevice) CreateRenderPipeline(desc *wgpu.RenderPipelineDescriptor) (*wgpu.RenderPipeline, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateRenderPipeline(desc)
}

// CreateComputePipeline 创建计算管线
// 线程安全：wgpu.Device.CreateComputePipeline 本身是线程安全的
func (rd *RenderDevice) CreateComputePipeline(desc *wgpu.ComputePipelineDescriptor) (*wgpu.ComputePipeline, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateComputePipeline(desc)
}

// CreateCommandEncoder 创建命令编码器
// 线程安全：wgpu.Device.CreateCommandEncoder 本身是线程安全的
func (rd *RenderDevice) CreateCommandEncoder(desc *wgpu.CommandEncoderDescriptor) (*wgpu.CommandEncoder, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateCommandEncoder(desc)
}

// CreateBindGroup 创建绑定组
// 线程安全：wgpu.Device.CreateBindGroup 本身是线程安全的
func (rd *RenderDevice) CreateBindGroup(desc *wgpu.BindGroupDescriptor) (*wgpu.BindGroup, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateBindGroup(desc)
}

// CreateBindGroupLayout 创建绑定组布局
// 线程安全：wgpu.Device.CreateBindGroupLayout 本身是线程安全的
func (rd *RenderDevice) CreateBindGroupLayout(desc *wgpu.BindGroupLayoutDescriptor) (*wgpu.BindGroupLayout, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateBindGroupLayout(desc)
}

// CreatePipelineLayout 创建管线布局
// 线程安全：wgpu.Device.CreatePipelineLayout 本身是线程安全的
func (rd *RenderDevice) CreatePipelineLayout(desc *wgpu.PipelineLayoutDescriptor) (*wgpu.PipelineLayout, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreatePipelineLayout(desc)
}

// CreateShaderModule 创建着色器模块
// 线程安全：wgpu.Device.CreateShaderModule 本身是线程安全的
func (rd *RenderDevice) CreateShaderModule(desc *wgpu.ShaderModuleDescriptor) (*wgpu.ShaderModule, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	return rd.device.CreateShaderModule(desc)
}

// CreateShaderModuleWGSL 创建 WGSL 着色器模块
// 这是 WGSL 编译/加载的核心入口
func (rd *RenderDevice) CreateShaderModuleWGSL(label string, code string) (*wgpu.ShaderModule, error) {
	if !rd.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	if code == "" {
		return nil, RenderError("wgsl code is empty")
	}
	return rd.device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: label,
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{
			Code: code,
		},
	})
}

// GetDevice 返回底层 wgpu 设备（仅供内部使用）
func (rd *RenderDevice) GetDevice() *wgpu.Device {
	return rd.device
}

// =========== 错误定义 ===========

type RenderError string

const (
	ErrDeviceNotInitialized  RenderError = "render device not initialized"
	ErrSurfaceNotInitialized RenderError = "render surface not initialized"
	ErrQueueNotInitialized   RenderError = "render queue not initialized"
)

func (e RenderError) Error() string {
	return string(e)
}
