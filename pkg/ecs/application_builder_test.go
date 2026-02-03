package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/system"
	"sync/atomic"
	"testing"
	"time"
)

// testBuilder 创建一个带默认插件的测试用 ApplicationBuilder
func testBuilder() *ApplicationBuilder {
	return NewApplicationBuilder().
		AddPlugins(DefaultPlugins()...)
}

// testBuilderMinimal 创建一个没有任何插件的测试用 ApplicationBuilder
// 用于需要精确控制系统数量的测试
func testBuilderMinimal() *ApplicationBuilder {
	return NewApplicationBuilder()
}

// 测试系统 - 启动系统
type startupTestSystem struct {
	count int32
}

func (s *startupTestSystem) Run(_ *system.Context) {
	atomic.AddInt32(&s.count, 1)
}

// 测试系统 - 更新系统
type updateTestSystem struct {
	count int32
	app   *Application
}

func (s *updateTestSystem) Run(_ *system.Context) {
	atomic.AddInt32(&s.count, 1)
	// 在第2次update时退出
	if atomic.LoadInt32(&s.count) >= 2 {
		(&AppExit{ExitCode: 0, Reason: "test exit"}).Emit(s.app)
	}
}

func TestApplicationBuilder(t *testing.T) {
	// 创建系统
	startupSys := &startupTestSystem{}
	updateSys := &updateTestSystem{}

	// 创建应用
	app := testBuilder().
		AddSystem(StartupStageName, startupSys).
		AddSystem(UpdateStageName, updateSys).
		Build()

	updateSys.app = app

	if app == nil {
		t.Error("应用构建失败")
	}

	// 验证 startup stage 存在
	startupStage := app.GetDispatcher().GetStage(StartupStageName)
	if startupStage == nil {
		t.Error("startup stage 不存在")
	}

	// 验证 update stage 存在
	updateStage := app.GetDispatcher().GetStage(UpdateStageName)
	if updateStage == nil {
		t.Error("update stage 不存在")
	}
}

func TestApplicationRunWithExit(t *testing.T) {
	startupSys := &startupTestSystem{}
	updateSys := &updateTestSystem{}

	builder := testBuilder().
		AddSystem(StartupStageName, startupSys).
		AddSystem(UpdateStageName, updateSys).
		SetTargetFPS(60)

	app := builder.GetApplication()
	updateSys.app = app

	// 在 goroutine 中运行，防止阻塞
	done := make(chan error, 1)
	go func() {
		done <- builder.Run()
	}()

	// 等待程序退出（应该在2个update周期后退出）
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("运行出错: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("程序运行超时，未能正确退出")
	}

	// 验证启动系统执行了一次
	if atomic.LoadInt32(&startupSys.count) != 1 {
		t.Errorf("启动系统执行次数错误，期望1次，实际%d次", startupSys.count)
	}

	// 验证更新系统执行了至少2次
	if atomic.LoadInt32(&updateSys.count) < 2 {
		t.Errorf("更新系统执行次数不足，期望>=2次，实际%d次", updateSys.count)
	}
}

func TestAppExit(t *testing.T) {
	app := NewApplication()

	// 创建并发送 AppExit 事件（应通过通道退出）
	exitEvt := &AppExit{
		ExitCode: 0,
		Reason:   "normal exit",
	}

	exitEvt.Emit(app)
	reader := app.GetEventReader()
	if reader == nil {
		t.Fatal("事件读取器为nil")
	}

	evt, ok := reader.Read()
	if !ok {
		t.Fatal("事件流未收到 AppExit")
	}
	if _, ok := evt.(*AppExit); !ok {
		if _, ok2 := evt.(AppExit); !ok2 {
			t.Fatalf("事件类型错误: %T", evt)
		}
	}
}

func TestMultipleStartupAndUpdateSystems(t *testing.T) {
	sys1 := &startupTestSystem{}
	sys2 := &startupTestSystem{}
	updateSys := &updateTestSystem{}

	builder := testBuilderMinimal().
		AddSystems(StartupStageName, sys1, sys2).
		AddSystem(UpdateStageName, updateSys)

	app := builder.GetApplication()
	updateSys.app = app

	// 构建
	builder.Build()

	// 验证 startup stage 包含2个系统
	startupStage := app.GetDispatcher().GetStage(StartupStageName)
	if len(startupStage.GetSystems()) != 2 {
		t.Errorf("startup stage 系统数错误，期望2个，实际%d个", len(startupStage.GetSystems()))
	}

	// 验证 update stage 包含1个系统
	updateStage := app.GetDispatcher().GetStage(UpdateStageName)
	if len(updateStage.GetSystems()) != 1 {
		t.Errorf("update stage 系统数错误，期望1个，实际%d个", len(updateStage.GetSystems()))
	}
}

func TestUpdateLoopConfig(t *testing.T) {
	config := DefaultUpdateLoopConfig()

	if config.TargetFPS != 60 {
		t.Errorf("默认 FPS 不正确，期望60，实际%d", config.TargetFPS)
	}

	if config.MaxDeltaTime != 100*time.Millisecond {
		t.Errorf("默认最大帧时间不正确")
	}

	if config.UseFixedUpdate {
		t.Error("默认不应该使用固定时间步长")
	}

	// 测试自定义配置
	builder := testBuilder().
		SetTargetFPS(30).
		SetUpdateLoopConfig(&UpdateLoopConfig{
			TargetFPS:      30,
			MaxDeltaTime:   50 * time.Millisecond,
			UseFixedUpdate: true,
		})

	if builder.updateLoopConfig.TargetFPS != 30 {
		t.Error("自定义 FPS 设置失败")
	}

	if builder.updateLoopConfig.MaxDeltaTime != 50*time.Millisecond {
		t.Error("自定义最大帧时间设置失败")
	}

	if !builder.updateLoopConfig.UseFixedUpdate {
		t.Error("自定义固定时间步长设置失败")
	}
}

func TestApplicationBuilderChaining(t *testing.T) {
	// 测试 builder 链式调用
	sys1 := &startupTestSystem{}
	sys2 := &updateTestSystem{}

	builder := testBuilder().
		AddSystem(StartupStageName, sys1).
		AddSystem(StartupStageName, sys1).
		AddSystem(UpdateStageName, sys2).
		SetTargetFPS(30).
		SetUpdateLoopConfig(&UpdateLoopConfig{TargetFPS: 30})

	app := builder.GetApplication()
	if app == nil {
		t.Error("链式构建失败")
	}

	// 验证可以获取应用实例
	if builder.GetApplication() != app {
		t.Error("GetApplication 返回值不一致")
	}
}

func TestStageOnlyExecution(t *testing.T) {
	// 测试只执行特定 stage
	startupSys := &startupTestSystem{}
	updateSys := &updateTestSystem{}

	app := testBuilder().
		AddSystem(StartupStageName, startupSys).
		AddSystem(UpdateStageName, updateSys).
		Build()

	// 只执行 startup stage
	app.GetDispatcher().UpdateWithStageName(StartupStageName)

	if atomic.LoadInt32(&startupSys.count) != 1 {
		t.Error("startup stage 执行失败")
	}

	// 只执行 update stage
	app.GetDispatcher().UpdateWithStageName(UpdateStageName)

	if atomic.LoadInt32(&updateSys.count) != 1 {
		t.Error("update stage 执行失败")
	}
}

// 集成测试 - 完整的 Builder + Run 流程
func TestIntegrationBuilderRun(t *testing.T) {
	initCount := int32(0)
	updateCount := int32(0)

	initSystem := system.SystemFunc(func(cmd *command.Commands) {
		atomic.AddInt32(&initCount, 1)
	})

	updateSystem := system.SystemFunc(func(cmd *command.Commands) {
		atomic.AddInt32(&updateCount, 1)
	})

	builder := testBuilder().
		AddSystem(StartupStageName, initSystem).
		AddSystem(UpdateStageName, updateSystem).
		SetTargetFPS(100)

	app := builder.GetApplication()

	// 在第一个 update 后退出
	go func() {
		time.Sleep(50 * time.Millisecond)
		app.Exit()
	}()

	// 运行应用
	err := builder.Run()
	if err != nil {
		t.Errorf("运行出错: %v", err)
	}

	// 验证初始化系统执行了一次
	if atomic.LoadInt32(&initCount) != 1 {
		t.Errorf("初始化系统执行次数错误，期望1次，实际%d次", initCount)
	}

	// 验证更新系统至少执行了一次
	if atomic.LoadInt32(&updateCount) < 1 {
		t.Errorf("更新系统未执行")
	}
}
