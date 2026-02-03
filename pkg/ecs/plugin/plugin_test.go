package plugin

import (
	"testing"
)

// MockPluginContext 用于测试的模拟上下文
type MockPluginContext struct {
	builder interface{}
	calls   int
}

func NewMockPluginContext() *MockPluginContext {
	return &MockPluginContext{
		builder: "mock_builder",
	}
}

func (m *MockPluginContext) GetBuilder() interface{} {
	m.calls++
	return m.builder
}

// TestPlugin 用于测试的插件
type TestPlugin struct {
	name  string
	built bool
}

func (tp *TestPlugin) Build(app PluginContext) {
	tp.built = true
	_ = app.GetBuilder() // 访问builder
}

func TestPlugin_Build(t *testing.T) {
	ctx := NewMockPluginContext()
	p := &TestPlugin{name: "test"}

	p.Build(ctx)

	if !p.built {
		t.Error("plugin should be built")
	}

	if ctx.calls != 1 {
		t.Errorf("expected 1 builder call, got %d", ctx.calls)
	}
}

func TestPlugins_Build(t *testing.T) {
	ctx := NewMockPluginContext()

	p1 := &TestPlugin{name: "plugin1"}
	p2 := &TestPlugin{name: "plugin2"}
	p3 := &TestPlugin{name: "plugin3"}

	plugins := NewPlugins(p1, p2, p3)

	plugins.Build(ctx)

	// 验证所有插件都被构建
	if !p1.built || !p2.built || !p3.built {
		t.Error("all plugins should be built")
	}

	if ctx.calls != 3 {
		t.Errorf("expected 3 builder calls, got %d", ctx.calls)
	}
}

func TestPlugins_Add(t *testing.T) {
	plugins := NewPlugins()

	p1 := &TestPlugin{name: "plugin1"}
	plugins.Add(p1)

	if len(plugins) != 1 {
		t.Errorf("expected 1 plugin, got %d", len(plugins))
	}

	p2 := &TestPlugin{name: "plugin2"}
	plugins.Add(p2)

	if len(plugins) != 2 {
		t.Errorf("expected 2 plugins, got %d", len(plugins))
	}
}

func TestPlugins_AddAll(t *testing.T) {
	plugins := NewPlugins()

	p1 := &TestPlugin{name: "plugin1"}
	p2 := &TestPlugin{name: "plugin2"}
	p3 := &TestPlugin{name: "plugin3"}

	plugins.AddAll(p1, p2, p3)

	if len(plugins) != 3 {
		t.Errorf("expected 3 plugins, got %d", len(plugins))
	}
}

func TestPluginFunc(t *testing.T) {
	ctx := NewMockPluginContext()
	called := false

	pluginFunc := PluginFunc(func(app PluginContext) {
		called = true
		_ = app.GetBuilder()
	})

	pluginFunc.Build(ctx)

	if !called {
		t.Error("plugin function should be called")
	}

	if ctx.calls != 1 {
		t.Errorf("expected 1 builder call, got %d", ctx.calls)
	}
}

func TestNestedPlugins(t *testing.T) {
	ctx := NewMockPluginContext()

	p1 := &TestPlugin{name: "plugin1"}
	p2 := &TestPlugin{name: "plugin2"}

	innerPlugins := NewPlugins(p1, p2)

	p3 := &TestPlugin{name: "plugin3"}
	outerPlugins := NewPlugins(innerPlugins, p3)

	outerPlugins.Build(ctx)

	// 验证嵌套插件都被构建
	if !p1.built || !p2.built || !p3.built {
		t.Error("all nested plugins should be built")
	}

	// innerPlugins 调用 1 次（其内部2个插件各调用1次）+ p3 调用 1 次
	// 但 innerPlugins 本身不调用 GetBuilder，只有 p1, p2, p3 调用
	if ctx.calls != 3 {
		t.Errorf("expected 3 builder calls, got %d", ctx.calls)
	}
}

func TestPlugins_CompositionPattern(t *testing.T) {
	// 测试组合模式：Plugins 本身是 Plugin
	var _ Plugin = Plugins{}
	var _ Plugin = &Plugins{}

	// 创建插件集合
	corePlugins := NewPlugins()
	graphicsPlugins := NewPlugins()

	// 组合成更大的集合
	allPlugins := NewPlugins(corePlugins, graphicsPlugins)

	// 验证类型
	if allPlugins == nil {
		t.Error("should create valid plugins collection")
	}
}

func TestBuilderPattern(t *testing.T) {
	// 测试 PluginBuilder 接口
	var _ PluginBuilder = (*TestPluginBuilder)(nil)
	
	builder := NewTestPluginBuilder("test")
	plugin := builder.WithValue(42).Build()
	
	ctx := NewMockPluginContext()
	plugin.Build(ctx)
	
	if ctx.calls != 1 {
		t.Errorf("expected 1 builder call, got %d", ctx.calls)
	}
}

// TestPluginBuilder 用于测试的插件构建器
type TestPluginBuilder struct {
	name  string
	value int
}

func NewTestPluginBuilder(name string) *TestPluginBuilder {
	return &TestPluginBuilder{
		name:  name,
		value: 0,
	}
}

func (tpb *TestPluginBuilder) WithValue(value int) *TestPluginBuilder {
	tpb.value = value
	return tpb
}

func (tpb *TestPluginBuilder) Build() Plugin {
	return &ConfiguredTestPlugin{
		name:  tpb.name,
		value: tpb.value,
	}
}

type ConfiguredTestPlugin struct {
	name  string
	value int
	built bool
}

func (ctp *ConfiguredTestPlugin) Build(app PluginContext) {
	ctp.built = true
	_ = app.GetBuilder()
}

func TestPluginBuilderChaining(t *testing.T) {
	// 测试链式调用
	plugin := NewTestPluginBuilder("chain").
		WithValue(100).
		Build()
	
	configured := plugin.(*ConfiguredTestPlugin)
	if configured.name != "chain" {
		t.Errorf("expected name 'chain', got '%s'", configured.name)
	}
	if configured.value != 100 {
		t.Errorf("expected value 100, got %d", configured.value)
	}
}

func TestPluginBuilderWithSimplePlugin(t *testing.T) {
	ctx := NewMockPluginContext()
	
	// 简单插件：直接使用
	simplePlugin := &TestPlugin{name: "simple"}
	
	// 可配置插件：通过 Builder 使用
	configuredPlugin := NewTestPluginBuilder("configured").
		WithValue(42).
		Build()
	
	// 混合使用
	plugins := NewPlugins(simplePlugin, configuredPlugin)
	plugins.Build(ctx)
	
	if ctx.calls != 2 {
		t.Errorf("expected 2 builder calls, got %d", ctx.calls)
	}
	
	if !simplePlugin.built {
		t.Error("simple plugin should be built")
	}
	
	if !configuredPlugin.(*ConfiguredTestPlugin).built {
		t.Error("configured plugin should be built")
	}
}
