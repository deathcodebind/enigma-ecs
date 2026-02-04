package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"github.com/rajveermalviya/go-webgpu/wgpu"
	"sort"
)

// ExtractCameraSystem 从主世界提取相机数据到渲染世界
// 在 Extract 阶段运行
//
// 功能：
// 1. 查询所有激活的相机（Camera + Transform + Projection）
// 2. 按 Priority 排序
// 3. 计算矩阵（View、Projection）
// 4. 为渲染世界创建 ExtractedCamera 列表
type ExtractCameraSystem struct {
	renderWorld *world.World
}

// NewExtractCameraSystem 创建相机提取系统
func NewExtractCameraSystem(renderWorld *world.World) *ExtractCameraSystem {
	return &ExtractCameraSystem{
		renderWorld: renderWorld,
	}
}

// Run 执行相机提取
// 这个系统应该在 Extract 阶段被调用
// 需要访问以下资源：RenderSurface（用于获取纹理视图和物理尺寸）
func (ecs *ExtractCameraSystem) Run(mainWorld *world.World, _ *command.Commands) {
	if ecs.renderWorld == nil {
		log.Warn("ecs.extract", "Render world not set for ExtractCameraSystem")
		return
	}

	// 确保资源存在
	if !world.HasResource[[]ExtractedCamera](ecs.renderWorld) {
		world.RegisterResource[[]ExtractedCamera](ecs.renderWorld)
		world.SetResource(ecs.renderWorld, make([]ExtractedCamera, 0))
	}

	// 获取 RenderSurface（如果存在）
	// 在 Extract 阶段，需要访问主世界的 RenderSurface 资源
	// 用于获取窗口尺寸和纹理视图
	var renderSurface *RenderSurface
	if rs, ok := world.GetResource[*RenderSurface](mainWorld); ok {
		renderSurface = rs
	}

	// 收集激活的相机
	activeCameras := make([]cameraData, 0)

	// 迭代所有实体
	for _, entity := range mainWorld.GetEntities().Dense() {
		// 获取 Camera 组件
		camera, hasCamera := world.GetComponent[Camera](mainWorld, entity)
		if !hasCamera {
			continue
		}

		// 检查是否激活
		if !camera.IsActive {
			continue
		}

		// 获取 Transform 组件
		transform, hasTransform := world.GetComponent[Transform](mainWorld, entity)
		if !hasTransform {
			continue
		}

		// 获取 Projection 组件
		projection, hasProjection := world.GetComponent[Projection](mainWorld, entity)
		if !hasProjection {
			continue
		}

		// 收集数据用于后续排序
		activeCameras = append(activeCameras, cameraData{
			entity:     entity,
			camera:     &camera,
			transform:  &transform,
			projection: &projection,
		})
	}

	// 按 Priority 排序（优先级越低越先渲染）
	sort.Slice(activeCameras, func(i, j int) bool {
		return activeCameras[i].camera.Priority < activeCameras[j].camera.Priority
	})

	// 为每个激活的相机创建 ExtractedCamera
	extracted := make([]ExtractedCamera, 0, len(activeCameras))

	for _, camData := range activeCameras {
		// 计算视图矩阵
		transformMatrix := camData.transform.GetMatrix()
		// 反转得到视图矩阵（世界到相机空间）
		viewMatrix := transformMatrix.Inv()

		// 获取投影矩阵
		projMatrix := camData.projection.GetMatrix()

		// 纹理视图由 Render 阶段获取，避免在 Extract 阶段重复获取
		var textureView *wgpu.TextureView

		// 获取物理窗口尺寸（如果可用）
		physicalWidth := uint32(1024)  // 默认值
		physicalHeight := uint32(768)  // 默认值
		textureFormat := wgpu.TextureFormat_RGBA8Unorm
		if renderSurface != nil && renderSurface.IsInitialized() {
			physicalWidth = renderSurface.GetWidth()
			physicalHeight = renderSurface.GetHeight()
			textureFormat = renderSurface.GetFormat()
		}

		// 创建 ExtractedCamera
		extracted = append(extracted, ExtractedCamera{
			Priority:         camData.camera.Priority,
			ClearColor:       camData.camera.ClearColor,
			Viewport:         camData.camera.Viewport,
			ViewMatrix:       viewMatrix,
			ProjectionMatrix: projMatrix,
			PhysicalWidth:    physicalWidth,
			PhysicalHeight:   physicalHeight,
			TextureFormat:    textureFormat,
			TextureView:      textureView,
		})
	}

	// 将提取的相机列表存储到渲染世界
	world.SetResource(ecs.renderWorld, extracted)

	if len(extracted) > 0 {
		log.Debug("ecs.extract",
			"Extracted cameras",
			"count", len(extracted),
		)
	}
}

// cameraData 用于临时存储相机及其相关组件
type cameraData struct {
	entity     world.EntityID
	camera     *Camera
	transform  *Transform
	projection *Projection
}
