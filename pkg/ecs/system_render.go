package ecs

import (
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// RenderSystem 在 Render 阶段执行 GPU 绘制
// 功能：
// 1. 获取渲染图（RenderGraph）
// 2. 为每个 RenderPass 执行绘制
// 3. 管理 GPU 命令和队列提交
type RenderSystem struct {
	renderWorld *world.World
}

// NewRenderSystem 创建 Render 系统
func NewRenderSystem(renderWorld *world.World) *RenderSystem {
	return &RenderSystem{
		renderWorld: renderWorld,
	}
}

// Run 执行 Render 阶段
func (rs *RenderSystem) Run(mainWorld *world.World, app interface{}) {
	if rs.renderWorld == nil {
		log.Warn("ecs.render", "Render world not set")
		return
	}

	// 获取 RenderDevice 和 RenderQueue
	renderDevice, deviceOk := world.GetResource[*RenderDevice](mainWorld)
	if !deviceOk || !renderDevice.IsInitialized() {
		log.Warn("ecs.render", "RenderDevice not found or not initialized")
		return
	}

	renderSurface, surfaceOk := world.GetResource[*RenderSurface](mainWorld)
	if !surfaceOk || !renderSurface.IsInitialized() {
		log.Warn("ecs.render", "RenderSurface not found or not initialized")
		return
	}

	// 获取渲染图
	renderGraph, graphOk := world.GetResource[*RenderGraph](rs.renderWorld)
	if !graphOk || len(renderGraph.Passes) == 0 {
		// 没有任何要渲染的内容，直接展示背景
		presentFrame(renderSurface)
		return
	}

	// 获取或创建命令编码器
	commandEncoder, err := renderDevice.GetDevice().CreateCommandEncoder(nil)
	if err != nil || commandEncoder == nil {
		log.Error("ecs.render", "Failed to create command encoder", "error", err)
		return
	}

	// 执行每个 RenderPass
	passCount := 0
	for _, pass := range renderGraph.Passes {
		if pass == nil || len(pass.Commands) == 0 {
			continue
		}

		// 获取当前纹理视图
		textureView, err := renderSurface.GetCurrentTexture()
		if err != nil || textureView == nil {
			log.Error("ecs.render",
				"Failed to get texture view",
				"error", err,
			)
			continue
		}

		// 创建 RenderPass
		clearColor := &wgpu.Color{
			R: float64(pass.ClearColor.R),
			G: float64(pass.ClearColor.G),
			B: float64(pass.ClearColor.B),
			A: float64(pass.ClearColor.A),
		}

		renderPass := commandEncoder.BeginRenderPass(
			&wgpu.RenderPassDescriptor{
				Label: "Main RenderPass",
				ColorAttachments: []wgpu.RenderPassColorAttachment{
					{
						View:       textureView,
						ClearValue: *clearColor,
						LoadOp:     wgpu.LoadOp_Clear,
						StoreOp:    wgpu.StoreOp_Store,
					},
				},
			},
		)

		if renderPass == nil {
			log.Error("ecs.render", "Failed to begin render pass")
			continue
		}

		// 执行所有绘制命令
		for _, drawCmd := range pass.Commands {
			if drawCmd == nil || drawCmd.Pipeline == nil || drawCmd.VertexBuffer == nil {
				continue
			}

			renderPass.SetPipeline(drawCmd.Pipeline)
			if drawCmd.BindGroup != nil {
				renderPass.SetBindGroup(0, drawCmd.BindGroup, nil)
			}

			renderPass.SetVertexBuffer(0, drawCmd.VertexBuffer, 0, ^uint64(0))

			if drawCmd.IndexBuffer != nil && drawCmd.IndexCount > 0 {
				renderPass.SetIndexBuffer(drawCmd.IndexBuffer, wgpu.IndexFormat_Uint32, 0, ^uint64(0))
				renderPass.DrawIndexed(drawCmd.IndexCount, drawCmd.InstanceCount, 0, 0, 0)
			} else if drawCmd.VertexCount > 0 {
				renderPass.Draw(drawCmd.VertexCount, drawCmd.InstanceCount, 0, 0)
			}
		}

		renderPass.End()
		renderPass.Release()
		passCount++
	}

	// 完成命令编码
	commandBuffer, err := commandEncoder.Finish(nil)
	if err != nil || commandBuffer == nil {
		log.Error("ecs.render", "Failed to finish command buffer", "error", err)
		return
	}

	// 提交命令到队列
	device := renderDevice.GetDevice()
	queue := device.GetQueue()
	queue.Submit(commandBuffer)

	// 显示结果
	presentFrame(renderSurface)

	log.Debug("ecs.render",
		"Rendered frame",
		"passes", passCount,
	)
}

// presentFrame 呈现当前帧到屏幕
func presentFrame(renderSurface *RenderSurface) {
	if renderSurface == nil {
		return
	}

	if err := renderSurface.Present(); err != nil {
		log.Error("ecs.render", "Failed to present", "error", err)
	}
}
