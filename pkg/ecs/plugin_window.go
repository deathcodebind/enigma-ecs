package ecs

import (
	"sync"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/rajveermalviya/go-webgpu/wgpu"
	wgpuext_glfw "github.com/rajveermalviya/go-webgpu/wgpuext/glfw"
)

// WindowInitializer 在主线程初始化窗口
// 必须在应用启动前在主线程调用
// macOS 要求 GLFW 初始化和窗口创建必须在主线程进行
type WindowInitializer struct {
	config WindowConfig
	once   sync.Once
	err    error
}

// WindowConfig 窗口配置
type WindowConfig struct {
	Title  string
	Width  int
	Height int
}

// DefaultWindowConfig 返回默认窗口配置
func DefaultWindowConfig() WindowConfig {
	return WindowConfig{
		Title:  "Enigma ECS",
		Width:  800,
		Height: 600,
	}
}

// NewWindowInitializer 创建初始化器
func NewWindowInitializer(config WindowConfig) *WindowInitializer {
	return &WindowInitializer{config: config}
}

// InitializeForApp 在主线程为应用初始化窗口
// 必须在应用启动前调用
func (wi *WindowInitializer) InitializeForApp(app *Application) error {
	var result error

	wi.once.Do(func() {
		// 初始化 GLFW（必须在主线程）
		if err := glfw.Init(); err != nil {
			result = err
			wi.err = err
			return
		}

		// 设置窗口提示：不使用 OpenGL
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)

		// 创建窗口（必须在主线程）
		window, err := glfw.CreateWindow(
			wi.config.Width,
			wi.config.Height,
			wi.config.Title,
			nil,
			nil,
		)
		if err != nil {
			result = err
			wi.err = err
			return
		}

		// 创建 wgpu 实例
		instance := wgpu.CreateInstance(nil)

		// 从 GLFW 窗口创建 wgpu Surface
		surface := instance.CreateSurface(wgpuext_glfw.GetSurfaceDescriptor(window))

		// 将窗口资源注册到 ECS
		windowRes := &Window{
			glfwWindow: window,
			instance:   instance,
			surface:    surface,
		}

		RegisterResource[*Window](app)
		SetResource(app, *windowRes)
	})

	return result
}

// Window 窗口资源
type Window struct {
	glfwWindow *glfw.Window
	instance   *wgpu.Instance
	surface    *wgpu.Surface
}

// ShouldClose 窗口是否应该关闭
func (w *Window) ShouldClose() bool {
	return w.glfwWindow.ShouldClose()
}

// GetGLFWWindow 获取底层 GLFW 窗口（用于高级用法）
func (w *Window) GetGLFWWindow() *glfw.Window {
	return w.glfwWindow
}

// GetInstance 获取 wgpu 实例
func (w *Window) GetInstance() *wgpu.Instance {
	return w.instance
}

// GetSurface 获取 wgpu Surface
func (w *Window) GetSurface() *wgpu.Surface {
	return w.surface
}

// GetSize 获取窗口大小
func (w *Window) GetSize() (width, height int) {
	return w.glfwWindow.GetSize()
}

// SetSize 设置窗口大小
func (w *Window) SetSize(width, height int) {
	w.glfwWindow.SetSize(width, height)
}

// SetTitle 设置窗口标题
func (w *Window) SetTitle(title string) {
	w.glfwWindow.SetTitle(title)
}

// PollEvents 轮询窗口事件
// 注意：这个方法必须从主线程调用（macOS 要求）
func (w *Window) PollEvents() {
	glfw.PollEvents()
}

// Destroy 销毁窗口资源
func (w *Window) Destroy() {
	if w.surface != nil {
		w.surface.Release()
	}
	if w.instance != nil {
		w.instance.Release()
	}
	if w.glfwWindow != nil {
		w.glfwWindow.Destroy()
	}
	glfw.Terminate()
}

// createGLFWWindow 在主线程中创建 GLFW 窗口
// 必须在主线程中调用（GLFW 要求）
func createGLFWWindow(cfg WindowConfig) (*Window, error) {
	// 初始化 GLFW（必须在主线程）
	if err := glfw.Init(); err != nil {
		return nil, err
	}

	// 设置窗口提示：不使用 OpenGL
	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)

	// 创建窗口（必须在主线程）
	glfwWindow, err := glfw.CreateWindow(
		cfg.Width,
		cfg.Height,
		cfg.Title,
		nil,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// 创建 wgpu 实例
	instance := wgpu.CreateInstance(nil)

	// 从 GLFW 窗口创建 wgpu Surface
	surface := instance.CreateSurface(wgpuext_glfw.GetSurfaceDescriptor(glfwWindow))

	return &Window{
		glfwWindow: glfwWindow,
		instance:   instance,
		surface:    surface,
	}, nil
}
