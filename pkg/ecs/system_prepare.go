package ecs

import (
	"enigma-ecs/pkg/ecs/world"
	"enigma-ecs/pkg/log"
	"github.com/rajveermalviya/go-webgpu/wgpu"
	"unsafe"
)

const defaultTriangleWGSL = `
struct VertexInput {
	@location(0) position: vec3<f32>,
	@location(1) color: vec4<f32>,
	@location(2) normal: vec3<f32>,
	@location(3) uv: vec2<f32>,
};

struct VertexOutput {
	@builtin(position) position: vec4<f32>,
	@location(0) color: vec4<f32>,
};

@vertex
fn vs_main(in: VertexInput) -> VertexOutput {
	var out: VertexOutput;
	out.position = vec4<f32>(in.position, 1.0);
	out.color = in.color;
	return out;
}

@fragment
fn fs_main(in: VertexOutput) -> @location(0) vec4<f32> {
	return in.color;
}
`

// PrepareSystem 在 Prepare 阶段为网格分配 GPU 缓冲区
// 功能：
// 1. 读取主世界的 Mesh 组件
// 2. 为每个网格分配顶点和索引缓冲区
// 3. 上传数据到 GPU
type PrepareSystem struct {
	renderWorld *world.World
}

// NewPrepareSystem 创建 Prepare 系统
func NewPrepareSystem(renderWorld *world.World) *PrepareSystem {
	return &PrepareSystem{
		renderWorld: renderWorld,
	}
}

// Run 执行 Prepare 阶段
func (ps *PrepareSystem) Run(mainWorld *world.World, app interface{}) {
	if ps.renderWorld == nil {
		log.Warn("ecs.prepare", "Render world not set")
		return
	}

	// 获取 RenderDevice
	renderDevice, ok := world.GetResource[*RenderDevice](mainWorld)
	if !ok {
		log.Warn("ecs.prepare", "RenderDevice not found")
		return
	}

	if !renderDevice.IsInitialized() {
		log.Warn("ecs.prepare", "RenderDevice not initialized")
		return
	}

	// 确保默认渲染管线存在
	renderSurface, surfaceOk := world.GetResource[*RenderSurface](mainWorld)
	if surfaceOk && renderSurface != nil && renderSurface.IsInitialized() {
		if !world.HasResource[*wgpu.RenderPipeline](ps.renderWorld) {
			world.RegisterResource[*wgpu.RenderPipeline](ps.renderWorld)
		}

		if pipeline, ok := world.GetResource[*wgpu.RenderPipeline](ps.renderWorld); !ok || pipeline == nil {
			pipeline, err := createDefaultRenderPipeline(renderDevice, renderSurface)
			if err != nil {
				log.Warn("ecs.prepare", "Failed to create default render pipeline", "error", err)
			} else {
				world.SetResource(ps.renderWorld, pipeline)
			}
		}
	}

	// 遍历主世界中的所有 Mesh 组件
	entityCount := 0
	meshCount := 0

	for _, entity := range mainWorld.GetEntities().Dense() {
		entityCount++

		// 尝试获取 Mesh 组件
		mesh, hasMesh := world.GetComponent[Mesh](mainWorld, entity)
		if !hasMesh {
			continue
		}

		meshCount++

		// 如果已经有 GPU 缓冲区，跳过
		if mesh.VertexBuffer != nil && mesh.IndexBuffer != nil {
			continue
		}

		// 创建顶点缓冲区
		if len(mesh.Vertices) > 0 {
			vertexData := meshVerticesToBytes(mesh.Vertices)
			vertexBufDesc := &wgpu.BufferInitDescriptor{
				Label:    "vertex_buffer",
				Contents: vertexData,
				Usage:    wgpu.BufferUsage_Vertex | wgpu.BufferUsage_CopyDst,
			}

			if vertexBuf, err := renderDevice.CreateBufferWithData(vertexBufDesc); err == nil && vertexBuf != nil {
				mesh.VertexBuffer = vertexBuf
			} else {
				log.Warn("ecs.prepare", "Failed to create vertex buffer", "entity", entity, "error", err)
			}
		}

		// 创建索引缓冲区
		if len(mesh.Indices) > 0 {
			indexData := meshIndicesToBytes(mesh.Indices)
			indexBufDesc := &wgpu.BufferInitDescriptor{
				Label:    "index_buffer",
				Contents: indexData,
				Usage:    wgpu.BufferUsage_Index | wgpu.BufferUsage_CopyDst,
			}

			if indexBuf, err := renderDevice.CreateBufferWithData(indexBufDesc); err == nil && indexBuf != nil {
				mesh.IndexBuffer = indexBuf
			} else {
				log.Warn("ecs.prepare", "Failed to create index buffer", "entity", entity, "error", err)
			}
		}

		// 将更新后的 Mesh 写回主世界（更新 GPU 缓冲区指针）
		// 注意：Mesh 是值类型，需要重新添加来更新
		world.AddComponent(mainWorld, entity, mesh)
	}

	log.Debug("ecs.prepare",
		"Prepared meshes",
		"total_entities", entityCount,
		"mesh_count", meshCount,
	)
}

func createDefaultRenderPipeline(renderDevice *RenderDevice, renderSurface *RenderSurface) (*wgpu.RenderPipeline, error) {
	if renderDevice == nil || !renderDevice.IsInitialized() {
		return nil, ErrDeviceNotInitialized
	}
	if renderSurface == nil || !renderSurface.IsInitialized() {
		return nil, RenderError("render surface not initialized")
	}

	shader, err := renderDevice.CreateShaderModuleWGSL("default_triangle_shader", defaultTriangleWGSL)
	if err != nil || shader == nil {
		return nil, RenderError("failed to create shader module")
	}

	layout, err := renderDevice.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		Label:            "default_pipeline_layout",
		BindGroupLayouts: nil,
	})
	if err != nil || layout == nil {
		return nil, RenderError("failed to create pipeline layout")
	}

	pipeline, err := renderDevice.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "default_triangle_pipeline",
		Layout: layout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers:    []wgpu.VertexBufferLayout{GetVertexBufferLayout()},
		},
		Fragment: &wgpu.FragmentState{
			Module:     shader,
			EntryPoint: "fs_main",
			Targets: []wgpu.ColorTargetState{
				{
					Format: renderSurface.GetFormat(),
					Blend: &wgpu.BlendState{
						Color: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_SrcAlpha,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
						Alpha: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_One,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
					},
					WriteMask: wgpu.ColorWriteMask_All,
				},
			},
		},
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopology_TriangleList,
			FrontFace: wgpu.FrontFace_CCW,
			CullMode:  wgpu.CullMode_None,
		},
		Multisample: wgpu.MultisampleState{
			Count:                  1,
			Mask:                   ^uint32(0),
			AlphaToCoverageEnabled: false,
		},
	})
	if err != nil || pipeline == nil {
		return nil, RenderError("failed to create render pipeline")
	}

	return pipeline, nil
}

// 辅助函数：将顶点列表转换为字节数据
func meshVerticesToBytes(vertices []Vertex) []byte {
	vertexSize := int(unsafe.Sizeof(Vertex{}))
	buf := make([]byte, len(vertices)*vertexSize)

	for i, v := range vertices {
		offset := i * vertexSize
		// 位置 (3 floats)
		posBytes := vertexPositionToBytes(v.Position)
		copy(buf[offset:offset+12], posBytes)
		// 颜色 (4 floats)
		colorBytes := vertexColorToBytes(v.Color)
		copy(buf[offset+12:offset+28], colorBytes)
		// 法向量 (3 floats)
		normalBytes := vertexNormalToBytes(v.Normal)
		copy(buf[offset+28:offset+40], normalBytes)
		// UV (2 floats)
		uvBytes := vertexUVToBytes(v.UV)
		copy(buf[offset+40:offset+48], uvBytes)
	}

	return buf
}

// 辅助函数：将索引列表转换为字节数据
func meshIndicesToBytes(indices []uint32) []byte {
	buf := make([]byte, len(indices)*4)
	for i, idx := range indices {
		indexBytes := uint32ToBytes(idx)
		copy(buf[i*4:i*4+4], indexBytes)
	}
	return buf
}

// 辅助函数：将顶点数据转换为字节
func vertexPositionToBytes(pos [3]float32) []byte {
	buf := make([]byte, 12)
	for i := 0; i < 3; i++ {
		f32ToBytes(pos[i], buf[i*4:])
	}
	return buf
}

func vertexColorToBytes(col [4]float32) []byte {
	buf := make([]byte, 16)
	for i := 0; i < 4; i++ {
		f32ToBytes(col[i], buf[i*4:])
	}
	return buf
}

func vertexNormalToBytes(norm [3]float32) []byte {
	buf := make([]byte, 12)
	for i := 0; i < 3; i++ {
		f32ToBytes(norm[i], buf[i*4:])
	}
	return buf
}

func vertexUVToBytes(uv [2]float32) []byte {
	buf := make([]byte, 8)
	for i := 0; i < 2; i++ {
		f32ToBytes(uv[i], buf[i*4:])
	}
	return buf
}

func f32ToBytes(f float32, buf []byte) {
	bits := *(*uint32)(unsafe.Pointer(&f))
	buf[0] = byte(bits)
	buf[1] = byte(bits >> 8)
	buf[2] = byte(bits >> 16)
	buf[3] = byte(bits >> 24)
}

func uint32ToBytes(u uint32) []byte {
	buf := make([]byte, 4)
	buf[0] = byte(u)
	buf[1] = byte(u >> 8)
	buf[2] = byte(u >> 16)
	buf[3] = byte(u >> 24)
	return buf
}
