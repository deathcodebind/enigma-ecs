package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/system"
	"testing"
)

// TestAppExitPriority 测试 AppExit 事件的优先级
// 验证 AppExit 事件在帧开始时优先处理，而不是在帧末尾
func TestAppExitPriority(t *testing.T) {
	builder := testBuilderMinimal()
	
	app := builder.GetApplication()
	
	frameCount := 0
	exitTriggered := false
	postExitRun := false
	
	// 创建一个系统：第 2 帧触发退出事件
	testSys := system.SystemFunc(func(cmd *command.Commands) {
		frameCount++
		t.Logf("Frame %d: update system running", frameCount)
		
		if frameCount == 2 {
			t.Log("Frame 2: triggering AppExit event")
			exitEvt := &AppExit{ExitCode: 0, Reason: "test priority"}
			exitEvt.Emit(app)
			exitTriggered = true
		}
		
		// 如果在退出事件发送后还运行了这个系统，说明优先级有问题
		if exitTriggered && frameCount > 2 {
			postExitRun = true
			t.Error("System ran after AppExit was triggered - priority not working")
		}
	})
	
	builder.AddSystem(UpdateStageName, testSys)

	builder.SetRunner(func(app *Application) error {
		for i := 0; i < 10; i++ {
			reader := app.GetEventReader()
			if reader != nil {
				for {
					evt, ok := reader.Read()
					if !ok {
						break
					}
					switch evt.(type) {
					case *AppExit, AppExit:
						app.Exit()
						return nil
					}
				}
			}

			app.UpdateStage(UpdateStageName)
			app.ProcessStoredEvents()
		}
		return nil
	})
	
	// 运行应用
	if err := builder.Run(); err != nil {
		t.Fatalf("Application run failed: %v", err)
	}
	
	// 验证结果
	if !exitTriggered {
		t.Error("AppExit event was not triggered")
	}
	
	if postExitRun {
		t.Error("Systems continued to run after AppExit event")
	}
	
	// 第 2 帧触发退出，第 3 帧开始时检测并退出
	// 所以 frameCount 应该是 2 或 3（取决于时序）
	if frameCount < 2 || frameCount > 3 {
		t.Errorf("Expected frame count 2-3, got %d", frameCount)
	}
	
	t.Logf("Test passed: AppExit priority working correctly, frames=%d", frameCount)
}
