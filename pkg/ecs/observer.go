package ecs

import (
	"enigma-ecs/pkg/ecs/command"
	"enigma-ecs/pkg/ecs/event"
	"enigma-ecs/pkg/ecs/system"
	"enigma-ecs/pkg/ecs/types"
)

// Observe 注册一个监听器来观察特定类型的事件
// 使用方式: Observe[MyEvent](app, func(evt MyEvent) { ... })
func Observe[T any](app *Application, handler func(evt T)) {
	obs := app.GetObserver()
	event.AddListener(obs, handler)
}

// ObserveSource 注册一个监听器来观察来自特定实体的事件
func ObserveSource[T any](app *Application, handler func(evt T), source types.EntityID) {
	obs := app.GetObserver()
	event.AddListenerForSource(obs, handler, source)
}

// ObserveTarget 注册一个监听器来观察针对特定实体的事件
func ObserveTarget[T any](app *Application, handler func(evt T), target types.EntityID) {
	obs := app.GetObserver()
	event.AddListenerForTarget(obs, handler, target)
}

// ObserveSourceAndTarget 注册一个监听器来观察来自特定source且针对特定target的事件
func ObserveSourceAndTarget[T any](app *Application, handler func(evt T), source, target types.EntityID) {
	obs := app.GetObserver()
	event.AddListenerForSourceAndTarget(obs, handler, source, target)
}

// ObserveWithFilter 注册一个带自定义过滤条件的监听器
func ObserveWithFilter[T any](app *Application, handler func(evt T), filter event.EventFilter) {
	obs := app.GetObserver()
	event.AddListenerWithFilter(obs, handler, filter)
}

// ObserveWithQueue 注册一个系统来观察特定类型的事件，使用独立的类型化队列
// 返回系统和队列，系统会自动从队列中读取并处理事件
func ObserveWithQueue[T any](app *Application, handler func(evt T)) (*system.ObserverSystem[T], *event.TypedEventQueue[T]) {
	queue := event.NewTypedEventQueue[T]()

	// 创建系统，在Update时处理队列中的事件
	observerSys := &system.ObserverSystem[T]{
		Handler: handler,
		Queue:   queue,
	}

	// 注册系统到app
	app.RegisterSys(system.SystemFunc(func(_ *command.Commands) {
		queue.ProcessAll(handler)
	}))

	return observerSys, queue
}
