package render

import (
	"enigma-ecs/pkg/ecs/world"
)

// RenderWorld 是一个资源，包含单独的渲染世界
// 用于存储从主世界提取的数据，供渲染管道使用
// 这样可以在 Extract、Prepare、Queue、Render 等阶段间共享数据
// 而不会污染主世界
type RenderWorld struct {
	world *world.World
}

// NewRenderWorld 创建一个新的渲染世界
func NewRenderWorld() *RenderWorld {
	return &RenderWorld{
		world: world.NewWorld(),
	}
}

// GetWorld 获取底层的渲染世界
func (rw *RenderWorld) GetWorld() *world.World {
	return rw.world
}
