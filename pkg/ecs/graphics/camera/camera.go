package camera

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/graphics/render"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// Camera 组件：标记一个实体为摄像机
// 配合 Transform 和 Projection 组件一起使用
type Camera struct {
	// 渲染优先级（数字越小优先级越高）
	// 多摄像机场景中用于排序
	Priority int32

	// 是否激活
	IsActive bool

	// 渲染目标类型
	RenderTarget RenderTargetType

	// 清除颜色
	ClearColor render.Color

	// 视口区域（相对于渲染目标）
	// nil 表示使用整个渲染目标
	Viewport *Viewport
}

// RenderTargetType 渲染目标类型
type RenderTargetType int

const (
	RenderTargetWindow  RenderTargetType = iota // 窗口后缓冲
	RenderTargetTexture                         // 离屏纹理
)

// Viewport 视口定义
type Viewport struct {
	X      float32
	Y      float32
	Width  float32
	Height float32
}

// NewCamera 创建默认摄像机
func NewCamera() Camera {
	return Camera{
		Priority:     0,
		IsActive:     true,
		RenderTarget: RenderTargetWindow,
		ClearColor:   render.Color{0.1, 0.1, 0.1, 1.0}, // 深灰色
		Viewport:     nil,
	}
}

// NewCamera2D 创建 2D 摄像机（使用默认正交投影）
func NewCamera2D() Camera {
	return NewCamera()
}

// NewCamera3D 创建 3D 摄像机（使用默认透视投影）
func NewCamera3D() Camera {
	cam := NewCamera()
	cam.ClearColor = render.Color{0.3, 0.5, 0.7, 1.0} // 天空蓝
	return cam
}

// =========== Projection 组件 ===========

// ProjectionType 投影类型
type ProjectionType int

const (
	ProjectionOrthographic ProjectionType = iota // 正交投影（2D）
	ProjectionPerspective                        // 透视投影（3D）
)

// Projection 投影组件：定义摄像机如何投影 3D 空间到 2D 屏幕
type Projection struct {
	Type ProjectionType

	// 正交投影参数
	Left   float32
	Right  float32
	Bottom float32
	Top    float32

	// 通用参数
	Near float32
	Far  float32

	// 透视投影参数
	FovY   float32 // 垂直视场角（弧度）
	Aspect float32 // 宽高比
}

// NewOrthographicProjection 创建正交投影（2D）
// width, height: 屏幕尺寸
func NewOrthographicProjection(width, height float32) Projection {
	return Projection{
		Type:   ProjectionOrthographic,
		Left:   0,
		Right:  width,
		Bottom: height,
		Top:    0,
		Near:   -1,
		Far:    1,
	}
}

// NewPerspectiveProjection 创建透视投影（3D）
// fovY: 视场角（度数）, aspect: 宽高比
func NewPerspectiveProjection(fovYDegrees, aspect float32) Projection {
	return Projection{
		Type:   ProjectionPerspective,
		FovY:   mgl32.DegToRad(fovYDegrees),
		Aspect: aspect,
		Near:   0.1,
		Far:    1000.0,
	}
}

// GetMatrix 获取投影矩阵
func (p *Projection) GetMatrix() mgl32.Mat4 {
	if p.Type == ProjectionOrthographic {
		return mgl32.Ortho(p.Left, p.Right, p.Bottom, p.Top, p.Near, p.Far)
	}
	return mgl32.Perspective(p.FovY, p.Aspect, p.Near, p.Far)
}

// UpdateAspect 更新宽高比（窗口大小变化时）
func (p *Projection) UpdateAspect(width, height float32) {
	if p.Type == ProjectionPerspective {
		p.Aspect = width / height
	} else if p.Type == ProjectionOrthographic {
		// 正交投影也需要更新边界
		p.Right = width
		p.Bottom = height
	}
}

// =========== ViewProjection 组件 ===========

// ViewProjection 缓存的视图投影矩阵
// 由系统自动更新，避免每帧重复计算
type ViewProjection struct {
	ViewMatrix       mgl32.Mat4
	ProjectionMatrix mgl32.Mat4
	ViewProjection   mgl32.Mat4 // VP = Projection * View
}

// NewViewProjection 创建默认 ViewProjection
func NewViewProjection() ViewProjection {
	return ViewProjection{
		ViewMatrix:       mgl32.Ident4(),
		ProjectionMatrix: mgl32.Ident4(),
		ViewProjection:   mgl32.Ident4(),
	}
}

// Update 更新矩阵（从 Transform 和 Projection 计算）
func (vp *ViewProjection) Update(transform *ecs.Transform, projection *Projection) {
	// View 矩阵是 Transform 的逆矩阵
	vp.ViewMatrix = transform.GetMatrix().Inv()
	vp.ProjectionMatrix = projection.GetMatrix()
	vp.ViewProjection = vp.ProjectionMatrix.Mul4(vp.ViewMatrix)
}

// =========== CameraBundle 便利构造器 ===========

// Camera2DBundle 2D 摄像机完整组件包
type Camera2DBundle struct {
	Camera         Camera
	Projection     Projection
	Transform      ecs.Transform
	ViewProjection ViewProjection
}

// NewCamera2DBundle 创建 2D 摄像机 Bundle
func NewCamera2DBundle(width, height float32) Camera2DBundle {
	return Camera2DBundle{
		Camera:         NewCamera2D(),
		Projection:     NewOrthographicProjection(width, height),
		Transform:      ecs.NewTransform(),
		ViewProjection: NewViewProjection(),
	}
}

// Camera3DBundle 3D 摄像机完整组件包
type Camera3DBundle struct {
	Camera         Camera
	Projection     Projection
	Transform      ecs.Transform
	ViewProjection ViewProjection
}

// NewCamera3DBundle 创建 3D 摄像机 Bundle
func NewCamera3DBundle(aspect float32) Camera3DBundle {
	return Camera3DBundle{
		Camera:         NewCamera3D(),
		Projection:     NewPerspectiveProjection(45.0, aspect),
		Transform:      ecs.NewTransformAt(0, 0, 5), // 默认位置稍远
		ViewProjection: NewViewProjection(),
	}
}

// =========== ExtractedCamera (内部渲染使用) ===========

// ExtractedCamera 从主世界提取到 RenderWorld 的摄像机数据
// 这是 RenderView 的直接来源
type ExtractedCamera struct {
	// 摄像机配置
	Priority   int32
	ClearColor render.Color
	Viewport   *Viewport

	// 变换矩阵
	ViewMatrix       mgl32.Mat4
	ProjectionMatrix mgl32.Mat4

	// 物理窗口尺寸
	PhysicalWidth  uint32
	PhysicalHeight uint32

	// 纹理格式
	TextureFormat wgpu.TextureFormat

	// 渲染目标
	TextureView *wgpu.TextureView
}

// ToRenderView 将 ExtractedCamera 转换为旧的 RenderView 格式（兼容过渡）
func (ec *ExtractedCamera) ToRenderView() *render.ExtractedView {
	viewport := render.Rect{
		X:      0,
		Y:      0,
		Width:  float32(ec.PhysicalWidth),
		Height: float32(ec.PhysicalHeight),
	}
	if ec.Viewport != nil {
		viewport = render.Rect{
			X:      ec.Viewport.X,
			Y:      ec.Viewport.Y,
			Width:  ec.Viewport.Width,
			Height: ec.Viewport.Height,
		}
	}

	view := &render.RenderView{
		ProjectionMatrix: Mat4FromMgl32(ec.ProjectionMatrix),
		ViewMatrix:       Mat4FromMgl32(ec.ViewMatrix),
		Viewport:         viewport,
		ClearColor:       ec.ClearColor,
		RenderTarget:     render.RenderTargetWindow, // 简化映射
		Layer:            uint32(ec.Priority),
		TextureFormat:    ec.TextureFormat,
	}

	return &render.ExtractedView{
		View:           view,
		PhysicalWidth:  ec.PhysicalWidth,
		PhysicalHeight: ec.PhysicalHeight,
		ScaleFactor:    1.0,
		TextureView:    ec.TextureView,
		NeedsRebuild:   false,
	}
}

// Mat4FromMgl32 将 mgl32.Mat4 转换为旧的 Matrix4 格式
func Mat4FromMgl32(m mgl32.Mat4) render.Matrix4 {
	var result render.Matrix4
	for i := 0; i < 16; i++ {
		result[i] = m[i]
	}
	return result
}
