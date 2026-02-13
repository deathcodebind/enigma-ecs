package render

import (
	"math"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// Color 标准 RGBA 颜色
type Color struct {
	R, G, B, A float32
}

var (
	ColorBlack       = Color{0, 0, 0, 1}
	ColorWhite       = Color{1, 1, 1, 1}
	ColorTransparent = Color{0, 0, 0, 0}
)

// Rect 表示屏幕矩形区域（用于视口）
type Rect struct {
	X, Y          float32
	Width, Height float32
}

// RenderTargetType 渲染目标类型
type RenderTargetType int

const (
	RenderTargetWindow  RenderTargetType = iota // 窗口后缓冲
	RenderTargetTexture                         // 离屏纹理
)

// Matrix4 列主序 4x4 矩阵（GPU 标准格式）
// 可用 math/glm 库或自实现，这里用数组便于传输
type Matrix4 [16]float32

// Mat4Perspective 创建透视投影矩阵（用于 3D）
func Mat4Perspective(fovY, aspect, near, far float32) Matrix4 {
	f := 1.0 / math.Tan(float64(fovY/2))
	result := Matrix4{}

	result[0] = float32(f / float64(aspect))
	result[5] = float32(f)
	result[10] = (far + near) / (near - far)
	result[11] = -1
	result[14] = (2 * far * near) / (near - far)

	return result
}

// Mat4Orthographic 创建正交投影矩阵（用于 2D）
func Mat4Orthographic(left, right, bottom, top, near, far float32) Matrix4 {
	result := Matrix4{}

	result[0] = 2 / (right - left)
	result[5] = 2 / (top - bottom)
	result[10] = -2 / (far - near)
	result[12] = -(right + left) / (right - left)
	result[13] = -(top + bottom) / (top - bottom)
	result[14] = -(far + near) / (far - near)
	result[15] = 1

	return result
}

// Mat4Identity 单位矩阵
func Mat4Identity() Matrix4 {
	m := Matrix4{}
	m[0], m[5], m[10], m[15] = 1, 1, 1, 1
	return m
}

// RenderView 统一的渲染视图配置
// 既支持 2D（正交投影）也支持 3D（透视投影）
type RenderView struct {
	// 投影矩阵（正交用于 2D，透视用于 3D）
	ProjectionMatrix Matrix4

	// 视图矩阵（摄像机变换）
	ViewMatrix Matrix4

	// 视口范围
	Viewport Rect

	// 清除颜色
	ClearColor Color

	// 渲染目标类型
	RenderTarget RenderTargetType

	// 图层（用于优先级排序）
	// 0-999: 2D 图层
	// 1000-1999: 3D 图层
	Layer uint32

	// 纹理格式（用于 Pipeline 创建）
	TextureFormat wgpu.TextureFormat
}

// NewRenderView2D 创建 2D 视图（正交投影）
func NewRenderView2D(width, height float32, clearColor Color) *RenderView {
	return &RenderView{
		ProjectionMatrix: Mat4Orthographic(0, width, height, 0, -1, 1),
		ViewMatrix:       Mat4Identity(),
		Viewport: Rect{
			X:      0,
			Y:      0,
			Width:  width,
			Height: height,
		},
		ClearColor:    clearColor,
		RenderTarget:  RenderTargetWindow,
		Layer:         0, // 2D 默认图层
		TextureFormat: wgpu.TextureFormat_BGRA8Unorm,
	}
}

// NewRenderView3D 创建 3D 视图（透视投影）
func NewRenderView3D(width, height, fovY, near, far float32, clearColor Color) *RenderView {
	aspect := width / height
	return &RenderView{
		ProjectionMatrix: Mat4Perspective(fovY, aspect, near, far),
		ViewMatrix:       Mat4Identity(),
		Viewport: Rect{
			X:      0,
			Y:      0,
			Width:  width,
			Height: height,
		},
		ClearColor:    clearColor,
		RenderTarget:  RenderTargetWindow,
		Layer:         1000, // 3D 默认图层
		TextureFormat: wgpu.TextureFormat_BGRA8Unorm,
	}
}

// ExtractedView 提取到 RenderWorld 的视图数据
// 包含物理尺寸等额外信息
type ExtractedView struct {
	// 渲染视图配置
	View *RenderView

	// 物理窗口大小
	PhysicalWidth  uint32
	PhysicalHeight uint32

	// DPI 缩放因子
	ScaleFactor float32

	// 纹理视图（Render 阶段创建）
	TextureView *wgpu.TextureView

	// 是否需要重建（窗口大小变化等）
	NeedsRebuild bool
}

// NewExtractedView 创建提取的视图
func NewExtractedView(view *RenderView, physWidth, physHeight uint32, scale float32) *ExtractedView {
	return &ExtractedView{
		View:           view,
		PhysicalWidth:  physWidth,
		PhysicalHeight: physHeight,
		ScaleFactor:    scale,
		NeedsRebuild:   false,
	}
}

// GetLogicalSize 获取逻辑尺寸（考虑 DPI 缩放）
func (ev *ExtractedView) GetLogicalSize() (float32, float32) {
	if ev.ScaleFactor <= 0 {
		ev.ScaleFactor = 1.0
	}
	logicalWidth := float32(ev.PhysicalWidth) / ev.ScaleFactor
	logicalHeight := float32(ev.PhysicalHeight) / ev.ScaleFactor
	return logicalWidth, logicalHeight
}
