package event

import (
	"enigma-ecs/pkg/ecs/types"
)

// Event 是所有事件必须实现的接口
// 事件携带source和target实体ID信息
type Event interface {
	// GetSource 返回发送事件的实体ID（可以是无效ID表示无source）
	GetSource() types.EntityID

	// GetTarget 返回事件目标实体ID（可以是无效ID表示广播）
	GetTarget() types.EntityID

	// SetSource 设置事件的source
	SetSource(source types.EntityID)

	// SetTarget 设置事件的target
	SetTarget(target types.EntityID)
}

// BaseEvent 是所有具体事件的基础结构体
// 包含source和target实体ID
type BaseEvent struct {
	Source types.EntityID
	Target types.EntityID
}

// NewBaseEvent 创建一个新的基础事件
func NewBaseEvent() BaseEvent {
	return BaseEvent{
		Source: types.EntityID{},
		Target: types.EntityID{},
	}
}

// NewBaseEventWithIDs 创建一个指定source和target的基础事件
func NewBaseEventWithIDs(source, target types.EntityID) BaseEvent {
	return BaseEvent{
		Source: source,
		Target: target,
	}
}

// GetSource 实现Event接口
func (be BaseEvent) GetSource() types.EntityID {
	return be.Source
}

// GetTarget 实现Event接口
func (be BaseEvent) GetTarget() types.EntityID {
	return be.Target
}

// SetSource 实现Event接口
func (be *BaseEvent) SetSource(source types.EntityID) {
	be.Source = source
}

// SetTarget 实现Event接口
func (be *BaseEvent) SetTarget(target types.EntityID) {
	be.Target = target
}

// HasSource 检查事件是否有有效的source
func (be BaseEvent) HasSource() bool {
	return be.Source.Index != 0
}

// HasTarget 检查事件是否有有效的target
func (be BaseEvent) HasTarget() bool {
	return be.Target.Index != 0
}

// IsBroadcast 检查事件是否是广播事件（无target）
func (be BaseEvent) IsBroadcast() bool {
	return be.Target.Index == 0
}

// SourceFiltered 过滤条件：检查事件是否来自指定实体
func SourceFiltered(eventSource types.EntityID) func(Event) bool {
	return func(evt Event) bool {
		return evt.GetSource() == eventSource
	}
}

// TargetFiltered 过滤条件：检查事件是否针对指定实体
func TargetFiltered(eventTarget types.EntityID) func(Event) bool {
	return func(evt Event) bool {
		target := evt.GetTarget()
		// 如果没有target或target与指定实体匹配，则返回true
		return target.Index == 0 || target == eventTarget
	}
}

// SourceOrBroadcast 过滤条件：检查事件是来自指定source或是广播事件
func SourceOrBroadcast(source types.EntityID) func(Event) bool {
	return func(evt Event) bool {
		eventSource := evt.GetSource()
		return eventSource == source || eventSource.Index == 0
	}
}
