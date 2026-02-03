package system

import (
	"enigma-ecs/pkg/ecs/event"
)

// ObserverSystem 是一个观察者系统，用于处理特定类型的事件
type ObserverSystem[T any] struct {
	Handler func(evt T)
	Queue   *event.TypedEventQueue[T]
}

// Run 实现System接口
func (os *ObserverSystem[T]) Run(_ *Context) {
	if os.Queue != nil {
		os.Queue.ProcessAll(os.Handler)
	}
}
