package ecs

import (
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// QueueSystem 在 Queue 阶段生成绘制命令
// 功能：
// 1. 读取 ExtractedCamera（从 Extract 阶段）
// 2. 遍历所有可渲染的对象（Material + Mesh + Transform）
// 3. 生成 DrawCommand 并组织到 RenderGraph 中
type QueueSystem struct {
	renderWorld *world.World
}

// NewQueueSystem 创建 Queue 系统
func NewQueueSystem(renderWorld *world.World) *QueueSystem {
	return &QueueSystem{
		renderWorld: renderWorld,
	}
}

// Run 执行 Queue 阶段
func (qs *QueueSystem) Run(mainWorld *world.World, app interface{}) {
	if qs.renderWorld == nil {
		log.Warn("ecs.queue", "Render world not set")
		return
	}

	// 获取提取的相机列表
	extractedCameras, ok := world.GetResource[[]ExtractedCamera](qs.renderWorld)
	if !ok || len(extractedCameras) == 0 {
		log.Warn("ecs.queue", "No extracted cameras found")
		return
	}

	// 获取默认渲染管线
	pipeline, pipelineOk := world.GetResource[*wgpu.RenderPipeline](qs.renderWorld)
	if !pipelineOk || pipeline == nil {
		log.Warn("ecs.queue", "RenderPipeline not found")
		return
	}

	// 初始化或获取 RenderGraph
	if !world.HasResource[*RenderGraph](qs.renderWorld) {
		world.RegisterResource[*RenderGraph](qs.renderWorld)
		world.SetResource(qs.renderWorld, NewRenderGraph())
	}

	renderGraph, _ := world.GetResource[*RenderGraph](qs.renderWorld)

	// 对每个相机生成渲染通道
	for cameraIdx, camera := range extractedCameras {
		// 创建 RenderPass
		pass := NewRenderPass(nil, camera.ClearColor) // TODO: 需要 ExtractedView
		if pass == nil {
			continue
		}

		// 收集所有可渲染的对象
		drawCommandCount := 0

		for _, entity := range mainWorld.GetEntities().Dense() {
			// 需要有 Material、Mesh 和 Transform
			_, hasMaterial := world.GetComponent[Material](mainWorld, entity)
			if !hasMaterial {
				continue
			}

			mesh, hasMesh := world.GetComponent[Mesh](mainWorld, entity)
			if !hasMesh || mesh.VertexBuffer == nil {
				continue
			}

			_, hasTransform := world.GetComponent[Transform](mainWorld, entity)
			if !hasTransform {
				continue
			}

			// 创建简单的绘制命令
			// （实际应该使用 RenderPipeline 和 BindGroup）
			cmd := &DrawCommand{
				Pipeline:      pipeline,
				VertexBuffer:  mesh.VertexBuffer,
				IndexBuffer:   mesh.IndexBuffer,
				IndexCount:    mesh.IndexCount,
				VertexCount:   mesh.VertexCount,
				InstanceCount: 1,
				BaseVertex:    0,
				BaseInstance:  0,
				Layer:         uint32(cameraIdx),
			}

			pass.AddCommand(cmd)
			drawCommandCount++
		}

		if len(pass.Commands) > 0 {
			// 按图层排序
			pass.SortCommandsByLayer()

			// 添加到渲染图
			passName := "camera_" + string(rune(cameraIdx))
			renderGraph.AddPass(passName, pass)
		}
	}

	log.Debug("ecs.queue",
		"Queued render passes",
		"passes", len(renderGraph.Passes),
	)
}
