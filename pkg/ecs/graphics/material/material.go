package material

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/graphics/render"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// Material 组件：定义对象如何渲染的外观
// 包含着色器和材质参数
type Material struct {
	// 着色器模块（由 RenderDevice 创建）
	VertexShader   *wgpu.ShaderModule
	FragmentShader *wgpu.ShaderModule

	// 材质参数（可选）
	Color     render.Color // 基础颜色
	Metallic  float32      // 金属度 [0.0, 1.0]
	Roughness float32      // 粗糙度 [0.0, 1.0]
}

// NewMaterial 创建默认材质
func NewMaterial() Material {
	return Material{
		VertexShader:   nil, // 需要通过 RenderDevice.CreateShaderModuleWGSL 创建
		FragmentShader: nil,
		Color:          render.Color{1.0, 1.0, 1.0, 1.0}, // 白色
		Metallic:       0.0,
		Roughness:      0.5,
	}
}

// =========== Mesh 组件 ===========

// Mesh 组件：定义几何体的顶点和索引数据
type Mesh struct {
	// 顶点数据
	Vertices []Vertex // 顶点列表

	// 索引数据
	Indices []uint32 // 索引列表（可选，如果为空则使用 Vertices 顺序）

	// GPU 缓冲区（由 Prepare 系统创建和维护）
	VertexBuffer *wgpu.Buffer
	IndexBuffer  *wgpu.Buffer

	// 顶点数量和索引数量缓存
	VertexCount uint32
	IndexCount  uint32
}

// Vertex 顶点数据结构
type Vertex struct {
	Position [3]float32 // 位置 (x, y, z)
	Color    [4]float32 // 颜色 (r, g, b, a)
	Normal   [3]float32 // 法向量 (nx, ny, nz)
	UV       [2]float32 // 纹理坐标 (u, v)
}

// GetVertexBufferLayout 获取顶点缓冲区布局（用于构建 RenderPipeline）
func GetVertexBufferLayout() wgpu.VertexBufferLayout {
	return wgpu.VertexBufferLayout{
		ArrayStride: uint64(12 * 4), // 12 floats * 4 bytes each
		StepMode:    wgpu.VertexStepMode_Vertex,
		Attributes: []wgpu.VertexAttribute{
			// Position: vec3<f32>
			{
				Format:         wgpu.VertexFormat_Float32x3,
				Offset:         0,
				ShaderLocation: 0,
			},
			// Color: vec4<f32>
			{
				Format:         wgpu.VertexFormat_Float32x4,
				Offset:         12,
				ShaderLocation: 1,
			},
			// Normal: vec3<f32>
			{
				Format:         wgpu.VertexFormat_Float32x3,
				Offset:         28,
				ShaderLocation: 2,
			},
			// UV: vec2<f32>
			{
				Format:         wgpu.VertexFormat_Float32x2,
				Offset:         40,
				ShaderLocation: 3,
			},
		},
	}
}

// NewMesh 创建空网格
func NewMesh() Mesh {
	return Mesh{
		Vertices:     make([]Vertex, 0),
		Indices:      make([]uint32, 0),
		VertexBuffer: nil,
		IndexBuffer:  nil,
		VertexCount:  0,
		IndexCount:   0,
	}
}

// NewTriangleMesh 创建一个简单的三角形网格
// 返回一个标准的 XY 平面上的三角形（Z = 0）
func NewTriangleMesh() Mesh {
	mesh := NewMesh()

	// 三个顶点：红、绿、蓝色的三角形
	mesh.Vertices = []Vertex{
		{
			Position: [3]float32{-0.5, -0.5, 0.0},
			Color:    [4]float32{1.0, 0.0, 0.0, 1.0}, // 红色
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{0.0, 0.0},
		},
		{
			Position: [3]float32{0.5, -0.5, 0.0},
			Color:    [4]float32{0.0, 1.0, 0.0, 1.0}, // 绿色
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{1.0, 0.0},
		},
		{
			Position: [3]float32{0.0, 0.5, 0.0},
			Color:    [4]float32{0.0, 0.0, 1.0, 1.0}, // 蓝色
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{0.5, 1.0},
		},
	}

	// 索引（顶点顺序）
	mesh.Indices = []uint32{0, 1, 2}

	mesh.VertexCount = uint32(len(mesh.Vertices))
	mesh.IndexCount = uint32(len(mesh.Indices))

	return mesh
}

// NewQuadMesh 创建一个四边形网格
func NewQuadMesh() Mesh {
	mesh := NewMesh()

	mesh.Vertices = []Vertex{
		{
			Position: [3]float32{-0.5, -0.5, 0.0},
			Color:    [4]float32{1.0, 0.0, 0.0, 1.0},
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{0.0, 0.0},
		},
		{
			Position: [3]float32{0.5, -0.5, 0.0},
			Color:    [4]float32{0.0, 1.0, 0.0, 1.0},
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{1.0, 0.0},
		},
		{
			Position: [3]float32{0.5, 0.5, 0.0},
			Color:    [4]float32{0.0, 0.0, 1.0, 1.0},
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{1.0, 1.0},
		},
		{
			Position: [3]float32{-0.5, 0.5, 0.0},
			Color:    [4]float32{1.0, 1.0, 0.0, 1.0},
			Normal:   [3]float32{0.0, 0.0, 1.0},
			UV:       [2]float32{0.0, 1.0},
		},
	}

	// 两个三角形的索引
	mesh.Indices = []uint32{
		0, 1, 2,
		0, 2, 3,
	}

	mesh.VertexCount = uint32(len(mesh.Vertices))
	mesh.IndexCount = uint32(len(mesh.Indices))

	return mesh
}

// =========== Bundle 组件包 ===========

// PbrMaterialBundle 基于物理的渲染材质包
type PbrMaterialBundle struct {
	Material  Material
	Mesh      Mesh
	Transform ecs.Transform
}

// NewPbrMaterialBundle 创建 PBR 材质包
func NewPbrMaterialBundle() PbrMaterialBundle {
	return PbrMaterialBundle{
		Material:  NewMaterial(),
		Mesh:      NewTriangleMesh(),
		Transform: ecs.NewTransform(),
	}
}
