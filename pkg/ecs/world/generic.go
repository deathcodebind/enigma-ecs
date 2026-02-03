package world

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/resource"
	"enigma-ecs/pkg/ecs/store"
)

// RegisterComponent 注册组件类型。
func RegisterComponent[T any](w *World) component.ID {
	return store.Register[T]()
}

// RegisterTag 注册标记组件类型。
func RegisterTag[T any](w *World) component.ID {
	return store.RegisterTag[T]()
}

// RegisterResource 注册资源类型。
func RegisterResource[T any](w *World) resource.ID {
	return resource.GlobalRegister[T]()
}

// SetResource 设置资源值。
func SetResource[T any](w *World, value T) bool {
	return resource.Set(w.resourceStore, value, w.CurrentTick())
}

// GetResource 获取资源值。
func GetResource[T any](w *World) (T, bool) {
	return resource.Get[T](w.resourceStore)
}

// HasResource 检查资源是否存在。
func HasResource[T any](w *World) bool {
	return resource.Has[T](w.resourceStore)
}

// RemoveResource 移除资源。
func RemoveResource[T any](w *World) bool {
	return resource.Remove[T](w.resourceStore, w.CurrentTick())
}

// AddComponent 添加组件到实体。
func AddComponent[T any](w *World, entityID EntityID, value T) bool {
	return store.AddComponent(w.componentStore, entityID, value, w.CurrentTick())
}

// GetComponent 从实体获取组件。
func GetComponent[T any](w *World, entityID EntityID) (T, bool) {
	return store.GetComponent[T](w.componentStore, entityID)
}

// HasComponent 检查实体是否有某个组件。
func HasComponent[T any](w *World, entityID EntityID) bool {
	return store.HasComponent[T](w.componentStore, entityID)
}

// RemoveComponent 从实体移除组件。
func RemoveComponent[T any](w *World, entityID EntityID) bool {
	return store.RemoveComponent[T](w.componentStore, entityID, w.CurrentTick())
}
