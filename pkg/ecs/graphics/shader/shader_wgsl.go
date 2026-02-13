package shader

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"sync"

	"enigma-ecs/pkg/ecs/graphics/render"

	"github.com/rajveermalviya/go-webgpu/wgpu"
)

// WGSLCompiler 提供 WGSL 编译与缓存能力
// 设计目标：
// 1. 线程安全（内部使用 sync.Map + 细粒度锁）
// 2. 支持从字符串或文件创建 ShaderModule
// 3. 基于内容哈希的去重缓存
//
// 注意：wgpu 内部会对 WGSL 进行编译/验证
// 这里的“编译”是指创建 ShaderModule 的过程
// 不包含离线编译或转换到 SPIR-V 的步骤

type WGSLCompiler struct {
	device *render.RenderDevice

	// key: hash(label+code)
	cache sync.Map

	mu sync.Mutex
}

// NewWGSLCompiler 创建 WGSL 编译器
func NewWGSLCompiler(device *render.RenderDevice) *WGSLCompiler {
	return &WGSLCompiler{device: device}
}

// LoadWGSLFromFile 从文件加载 WGSL 源码
func LoadWGSLFromFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// CreateModule 从 WGSL 源码创建 ShaderModule
func (c *WGSLCompiler) CreateModule(label string, code string) (*wgpu.ShaderModule, error) {
	if c == nil || c.device == nil {
		return nil, render.ErrDeviceNotInitialized
	}
	if code == "" {
		return nil, render.RenderError("wgsl code is empty")
	}

	key := hashWGSL(label, code)
	if cached, ok := c.cache.Load(key); ok {
		if module, ok := cached.(*wgpu.ShaderModule); ok {
			return module, nil
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if cached, ok := c.cache.Load(key); ok {
		if module, ok := cached.(*wgpu.ShaderModule); ok {
			return module, nil
		}
	}

	module, err := c.device.CreateShaderModuleWGSL(label, code)
	if err != nil {
		return nil, err
	}

	c.cache.Store(key, module)
	return module, nil
}

// CreateModuleFromFile 从文件创建 ShaderModule
func (c *WGSLCompiler) CreateModuleFromFile(label string, path string) (*wgpu.ShaderModule, error) {
	code, err := LoadWGSLFromFile(path)
	if err != nil {
		return nil, err
	}
	return c.CreateModule(label, code)
}

// Invalidate 从缓存中删除指定 WGSL
func (c *WGSLCompiler) Invalidate(label string, code string) {
	if c == nil {
		return
	}
	key := hashWGSL(label, code)
	c.cache.Delete(key)
}

// Clear 清空缓存
func (c *WGSLCompiler) Clear() {
	if c == nil {
		return
	}
	c.cache.Range(func(key, _ any) bool {
		c.cache.Delete(key)
		return true
	})
}

func hashWGSL(label string, code string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(label))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(code))
	return hex.EncodeToString(h.Sum(nil))
}
