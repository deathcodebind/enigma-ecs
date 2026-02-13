package graphics

// 重导出相机组件
import (
	"enigma-ecs/pkg/ecs/graphics/camera"
	"enigma-ecs/pkg/ecs/graphics/material"
	"enigma-ecs/pkg/ecs/graphics/render"
)

// 相机类型
type (
	Camera           = camera.Camera
	Projection       = camera.Projection
	ViewProjection   = camera.ViewProjection
	Camera2DBundle   = camera.Camera2DBundle
	Camera3DBundle   = camera.Camera3DBundle
	ExtractedCamera  = camera.ExtractedCamera
	RenderTargetType = camera.RenderTargetType
)

// 材质类型
type (
	Material          = material.Material
	Mesh              = material.Mesh
	Vertex            = material.Vertex
	PbrMaterialBundle = material.PbrMaterialBundle
)

// 渲染类型
type (
	RenderDevice   = render.RenderDevice
	RenderSurface  = render.RenderSurface
	RenderQueue    = render.RenderQueue
	RenderView     = render.RenderView
	RenderWorld    = render.RenderWorld
	DrawCommand    = render.DrawCommand
	Color          = render.Color
	Matrix4        = render.Matrix4
	RenderAdapter  = render.RenderAdapter
	RenderInstance = render.RenderInstance
	ExtractedView  = render.ExtractedView
)

// 导出常量
const (
	RenderTargetWindow  = camera.RenderTargetWindow
	RenderTargetTexture = camera.RenderTargetTexture
)

// 导出构造函数
var (
	NewCamera                 = camera.NewCamera
	NewCamera2D               = camera.NewCamera2D
	NewCamera3D               = camera.NewCamera3D
	NewOrthographicProjection = camera.NewOrthographicProjection
	NewPerspectiveProjection  = camera.NewPerspectiveProjection
	NewViewProjection         = camera.NewViewProjection
	NewCamera2DBundle         = camera.NewCamera2DBundle
	NewCamera3DBundle         = camera.NewCamera3DBundle
	NewMaterial               = material.NewMaterial
	NewMesh                   = material.NewMesh
	NewTriangleMesh           = material.NewTriangleMesh
	NewPbrMaterialBundle      = material.NewPbrMaterialBundle
	NewRenderDevice           = render.NewRenderDevice
	NewRenderSurface          = render.NewRenderSurface
	NewRenderQueue            = render.NewRenderQueue
	NewRenderWorld            = render.NewRenderWorld
	NewRenderInstance         = render.NewRenderInstance
	NewRenderAdapter          = render.NewRenderAdapter
)

// 导出错误
var (
	ErrDeviceNotInitialized  = render.ErrDeviceNotInitialized
	ErrSurfaceNotInitialized = render.ErrSurfaceNotInitialized
	ErrQueueNotInitialized   = render.ErrQueueNotInitialized
)
