package render

import (
	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// RenderInstance 是单例资源，代表 wgpu 全局实例
type RenderInstance struct {
	Instance *wgpu.Instance
}

// NewRenderInstance 创建渲染实例
func NewRenderInstance(instance *wgpu.Instance) *RenderInstance {
	return &RenderInstance{Instance: instance}
}

// GetInstance 获取底层 wgpu 实例
func (ri *RenderInstance) GetInstance() *wgpu.Instance {
	return ri.Instance
}

// =========== RenderAdapter ===========

// RenderAdapter 是单例资源，代表选定的 GPU 适配器
type RenderAdapter struct {
	adapter *wgpu.Adapter
	props   *wgpu.AdapterProperties
}

// NewRenderAdapter 创建渲染适配器
func NewRenderAdapter(adapter *wgpu.Adapter) *RenderAdapter {
	props := adapter.GetProperties()
	return &RenderAdapter{
		adapter: adapter,
		props:   &props,
	}
}

// GetAdapter 获取底层 wgpu 适配器
func (ra *RenderAdapter) GetAdapter() *wgpu.Adapter {
	return ra.adapter
}

// GetInfo 获取适配器信息（只读）
func (ra *RenderAdapter) GetProperties() *wgpu.AdapterProperties {
	return ra.props
}
