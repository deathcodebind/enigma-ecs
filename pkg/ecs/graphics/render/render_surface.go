package render

import (
	"sync"
	"sync/atomic"

	"enigma-ecs/pkg/ecs/world"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// RenderSurface 管理窗口 SwapChain 及其配置
// 设计目标：
// 1. 线程安全（初始化与重建互斥）
// 2. 支持 SwapChain 重建（窗口大小变化）
// 3. 提供当前帧的纹理视图
//
// 使用场景：
// - Bevy 风格的主屏幕渲染
// - 支持窗口大小动态变化
type RenderSurface struct {
	surface   *wgpu.Surface
	swapChain *wgpu.SwapChain
	config    *wgpu.SwapChainDescriptor
	format    wgpu.TextureFormat

	// 初始化管理
	initOnce      sync.Once
	initialized   atomic.Bool
	rebuildMutex  sync.Mutex
	createdAtTick world.Tick

	// 当前帧状态
	currentTextureView *wgpu.TextureView
}

// NewRenderSurface 创建 RenderSurface
// 需要已初始化的 surface（来自 Window 资源）
func NewRenderSurface(
	device *RenderDevice,
	adapter *RenderAdapter,
	surface *wgpu.Surface,
	width int,
	height int,
	tick world.Tick,
) (*RenderSurface, error) {
	if device == nil || !device.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	if surface == nil {
		return nil, RenderError("surface is nil")
	}
	if width <= 0 || height <= 0 {
		return nil, RenderError("invalid surface dimensions")
	}

	rs := &RenderSurface{
		surface:       surface,
		createdAtTick: tick,
	}

	// 查询表面格式
	caps := surface.GetCapabilities(adapter.GetAdapter())
	if len(caps.Formats) == 0 {
		return nil, RenderError("no supported surface formats")
	}
	rs.format = caps.Formats[0]

	// 创建 SwapChain
	config := &wgpu.SwapChainDescriptor{
		Usage:       wgpu.TextureUsage_RenderAttachment,
		Format:      rs.format,
		Width:       uint32(width),
		Height:      uint32(height),
		PresentMode: wgpu.PresentMode_Fifo,
	}
	rs.config = config

	swapChain, err := device.GetDevice().CreateSwapChain(surface, config)
	if err != nil || swapChain == nil {
		return nil, RenderError("failed to create swap chain")
	}
	rs.swapChain = swapChain

	rs.initialized.Store(true)
	return rs, nil
}

// IsInitialized 检查 RenderSurface 是否已初始化
func (rs *RenderSurface) IsInitialized() bool {
	if rs == nil {
		return false
	}
	return rs.initialized.Load()
}

// GetFormat 获取表面格式
func (rs *RenderSurface) GetFormat() wgpu.TextureFormat {
	if rs == nil {
		return wgpu.TextureFormat_RGBA8Unorm
	}
	return rs.format
}

// GetWidth 获取 SwapChain 宽度
func (rs *RenderSurface) GetWidth() uint32 {
	if rs == nil || rs.config == nil {
		return 0
	}
	return rs.config.Width
}

// GetHeight 获取 SwapChain 高度
func (rs *RenderSurface) GetHeight() uint32 {
	if rs == nil || rs.config == nil {
		return 0
	}
	return rs.config.Height
}

// GetCurrentTexture 获取当前帧的后缓冲纹理视图
// 这个调用会阻塞直到纹理可用
// 主要在 Render 阶段调用
func (rs *RenderSurface) GetCurrentTexture() (*wgpu.TextureView, error) {
	if !rs.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}

	rs.rebuildMutex.Lock()
	defer rs.rebuildMutex.Unlock()

	// 如果本帧已经获取过纹理视图，直接复用
	if rs.currentTextureView != nil {
		return rs.currentTextureView, nil
	}

	// 获取 SwapChain 的当前纹理视图
	textureView, err := rs.swapChain.GetCurrentTextureView()
	if err != nil || textureView == nil {
		return nil, RenderError("failed to get swap chain texture view")
	}

	rs.currentTextureView = textureView
	return textureView, nil
}

// GetTextureView 直接从 SwapChain 获取纹理视图
// SwapChain.GetCurrentTextureView 已经返回视图，无需再包装
func (rs *RenderSurface) GetTextureView() (*wgpu.TextureView, error) {
	return rs.GetCurrentTexture()
}

// Present 将当前帧提交到显示器
// 在 Render 阶段完成后调用
func (rs *RenderSurface) Present() error {
	if !rs.IsInitialized() {
		return ErrDeviceNotInitialized
	}

	rs.rebuildMutex.Lock()
	defer rs.rebuildMutex.Unlock()

	// 提交当前帧
	if rs.swapChain != nil {
		rs.swapChain.Present()
	}

	// 释放当前帧纹理视图
	if rs.currentTextureView != nil {
		rs.currentTextureView.Release()
		rs.currentTextureView = nil
	}
	return nil
}

// Resize 重建 SwapChain（窗口大小变化时调用）
func (rs *RenderSurface) Resize(device *RenderDevice, width int, height int) error {
	if !rs.IsInitialized() {
		return ErrDeviceNotInitialized
	}
	if width <= 0 || height <= 0 {
		return RenderError("invalid resize dimensions")
	}

	rs.rebuildMutex.Lock()
	defer rs.rebuildMutex.Unlock()

	// 释放旧的 SwapChain
	if rs.swapChain != nil {
		rs.swapChain.Release()
	}

	// 重建配置
	rs.config.Width = uint32(width)
	rs.config.Height = uint32(height)

	// 创建新 SwapChain
	newSwapChain, err := device.GetDevice().CreateSwapChain(rs.surface, rs.config)
	if err != nil || newSwapChain == nil {
		return RenderError("failed to recreate swap chain after resize")
	}

	rs.swapChain = newSwapChain
	rs.currentTextureView = nil

	return nil
}

// Release 释放资源
func (rs *RenderSurface) Release() {
	if rs == nil {
		return
	}

	rs.rebuildMutex.Lock()
	defer rs.rebuildMutex.Unlock()

	if rs.swapChain != nil {
		rs.swapChain.Release()
		rs.swapChain = nil
	}

	if rs.surface != nil {
		rs.surface.Release()
		rs.surface = nil
	}

	rs.currentTextureView = nil
	rs.initialized.Store(false)
}
