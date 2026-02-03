package main

import (
	"enigma-ecs/pkg/ecs"
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/log"
	"fmt"
	"time"
)

type SimpleEvent struct {
	event.BaseEvent
	Message string
}

func main() {
	builder := ecs.NewApplicationBuilder().
		SetTargetFPS(5).
		EnableDebugLog(log.LevelDebug)
	app := builder.GetApplication()

	// 注册事件
	eventName := event.RegisterEventType[SimpleEvent](SimpleEvent{})
	fmt.Printf("Event name: %s\n", eventName)

	// 注册观察器
	fmt.Printf("Registering observer for %s\n", eventName)
	
	// 直接获取 observer 来检查状态
	obs := app.GetObserver()
	
	app.Observe(eventName, func(eventData any) {
		fmt.Println("*** TRIGGER CALLED ***")
		if evt, ok := eventData.(SimpleEvent); ok {
			fmt.Printf("Received: %s\n", evt.Message)
		}
	})
	
	// 检查 observer 是否正确注册了监听器
	fmt.Printf("Observer: %v\n", obs)
	fmt.Printf("Observer is nil: %v\n", obs == nil)

	// 系统：发送事件
	testSys := system.SystemFunc(func(cmd *command.Commands) {
		fmt.Println("[System] Storing event...")
		evt := SimpleEvent{Message: "Hello from system"}
		app.StoreNamedEvent(eventName, evt)
	})

	builder.AddSystem(ecs.UpdateStageName, testSys)

	// 运行几次迭代后退出
	go func() {
		// 等待一些时间后退出
		time.Sleep(2 * time.Second)
		exitEvt := &ecs.AppExit{ExitCode: 0}
		exitEvt.Emit(app)
	}()

	err := builder.Run()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Println("Done!")
}
