package ecs

import (
	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// DrawCommand 统一的 GPU 绘制命令
// 既支持 2D Sprite 也支持 3D Mesh
type DrawCommand struct {
	// 渲染管线
	Pipeline *wgpu.RenderPipeline

	// 绑定组（纹理、采样器、常量缓冲等）
	BindGroup *wgpu.BindGroup

	// 顶点缓冲
	VertexBuffer *wgpu.Buffer
	VertexCount  uint32

	// 索引缓冲（可选）
	IndexBuffer *wgpu.Buffer
	IndexCount  uint32

	// 实例化参数
	InstanceCount  uint32
	BaseVertex     uint32
	BaseInstance   uint32

	// 所属图层（用于排序）
	Layer uint32
}

// DrawIndexedCommand 创建索引绘制命令
func NewDrawIndexedCommand(
	pipeline *wgpu.RenderPipeline,
	bindGroup *wgpu.BindGroup,
	vertexBuffer *wgpu.Buffer,
	indexBuffer *wgpu.Buffer,
	indexCount uint32,
	layer uint32,
) *DrawCommand {
	return &DrawCommand{
		Pipeline:      pipeline,
		BindGroup:     bindGroup,
		VertexBuffer:  vertexBuffer,
		VertexCount:   0, // 用 IndexCount 代替
		IndexBuffer:   indexBuffer,
		IndexCount:    indexCount,
		InstanceCount: 1,
		BaseVertex:    0,
		BaseInstance:  0,
		Layer:         layer,
	}
}

// DrawNonIndexedCommand 创建非索引绘制命令
func NewDrawNonIndexedCommand(
	pipeline *wgpu.RenderPipeline,
	bindGroup *wgpu.BindGroup,
	vertexBuffer *wgpu.Buffer,
	vertexCount uint32,
	layer uint32,
) *DrawCommand {
	return &DrawCommand{
		Pipeline:      pipeline,
		BindGroup:     bindGroup,
		VertexBuffer:  vertexBuffer,
		VertexCount:   vertexCount,
		IndexBuffer:   nil,
		IndexCount:    0,
		InstanceCount: 1,
		BaseVertex:    0,
		BaseInstance:  0,
		Layer:         layer,
	}
}

// RenderPass 单次渲染通道
// 包含一个 ExtractedView 和对应的所有绘制命令
type RenderPass struct {
	// 渲染视图
	View *ExtractedView

	// 该通道的所有绘制命令
	Commands []*DrawCommand

	// 加载操作（清屏颜色）
	LoadOp wgpu.LoadOp

	// 清屏颜色
	ClearColor Color
}

// NewRenderPass 创建渲染通道
func NewRenderPass(view *ExtractedView, clearColor Color) *RenderPass {
	return &RenderPass{
		View:       view,
		Commands:   make([]*DrawCommand, 0, 128),
		LoadOp:     wgpu.LoadOp_Clear,
		ClearColor: clearColor,
	}
}

// AddCommand 向渲染通道添加绘制命令
func (rp *RenderPass) AddCommand(cmd *DrawCommand) {
	if rp == nil || cmd == nil {
		return
	}
	rp.Commands = append(rp.Commands, cmd)
}

// SortCommandsByLayer 按图层排序绘制命令（对 2D/3D 混合很重要）
func (rp *RenderPass) SortCommandsByLayer() {
	if rp == nil || len(rp.Commands) == 0 {
		return
	}

	// 简单的冒泡排序（实际可用快排优化）
	for i := 0; i < len(rp.Commands); i++ {
		for j := i + 1; j < len(rp.Commands); j++ {
			if rp.Commands[j].Layer < rp.Commands[i].Layer {
				rp.Commands[i], rp.Commands[j] = rp.Commands[j], rp.Commands[i]
			}
		}
	}
}

// ExecuteOnDevice 在 GPU 上执行该渲染通道
// device 和 queue 应该来自 RenderDevice 和 RenderQueue
func (rp *RenderPass) ExecuteOnDevice(
	device *RenderDevice,
	queue *RenderQueue,
	commandEncoder *wgpu.CommandEncoder,
) error {
	if rp == nil || rp.View == nil || rp.View.TextureView == nil {
		return RenderError("invalid render pass or texture view")
	}
	if commandEncoder == nil {
		return RenderError("command encoder is nil")
	}

	// 创建 RenderPass
	renderPass := commandEncoder.BeginRenderPass(&wgpu.RenderPassDescriptor{
		Label:      "render_pass",
		ColorAttachments: []wgpu.RenderPassColorAttachment{
			{
				View: rp.View.TextureView,
				LoadOp: rp.LoadOp,
				ClearValue: wgpu.Color{
					R: float64(rp.ClearColor.R),
					G: float64(rp.ClearColor.G),
					B: float64(rp.ClearColor.B),
					A: float64(rp.ClearColor.A),
				},
				StoreOp: wgpu.StoreOp_Store,
			},
		},
	})

	if renderPass == nil {
		return RenderError("failed to create render pass")
	}
	defer renderPass.End()

	// 执行所有绘制命令
	for _, cmd := range rp.Commands {
		if cmd == nil || cmd.Pipeline == nil || cmd.VertexBuffer == nil {
			continue
		}

		renderPass.SetPipeline(cmd.Pipeline)
		if cmd.BindGroup != nil {
			renderPass.SetBindGroup(0, cmd.BindGroup, nil)
		}

		renderPass.SetVertexBuffer(0, cmd.VertexBuffer, 0, 0)

		if cmd.IndexBuffer != nil && cmd.IndexCount > 0 {
			renderPass.SetIndexBuffer(cmd.IndexBuffer, wgpu.IndexFormat_Uint32, 0, 0)
			renderPass.DrawIndexed(cmd.IndexCount, cmd.InstanceCount, 0, int32(cmd.BaseVertex), cmd.BaseInstance)
		} else if cmd.VertexCount > 0 {
			renderPass.Draw(cmd.VertexCount, cmd.InstanceCount, uint32(0), uint32(0))
		}
	}

	return nil
}

// RenderGraph 最简单的 DAG：一个 View + 多个 Pass
// 用于组织复杂的多目标/后处理渲染
type RenderGraph struct {
	Passes map[string]*RenderPass
}

// NewRenderGraph 创建渲染图
func NewRenderGraph() *RenderGraph {
	return &RenderGraph{
		Passes: make(map[string]*RenderPass),
	}
}

// AddPass 添加渲染通道
func (rg *RenderGraph) AddPass(name string, pass *RenderPass) {
	if rg == nil {
		return
	}
	rg.Passes[name] = pass
}

// GetPass 获取渲染通道
func (rg *RenderGraph) GetPass(name string) *RenderPass {
	if rg == nil {
		return nil
	}
	return rg.Passes[name]
}
