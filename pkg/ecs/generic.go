package ecs

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/resource"
	"enigma-ecs/pkg/ecs/world"
)

// RegisterComponent 注册组件类型。
func RegisterComponent[T any](app *Application) component.ID {
	return world.RegisterComponent[T](app.world)
}

// RegisterTag 注册标记组件类型。
func RegisterTag[T any](app *Application) component.ID {
	return world.RegisterTag[T](app.world)
}

// AddComponent 给实体添加一个组件。
func AddComponent[T any](app *Application, entityID world.EntityID, value T) bool {
	return world.AddComponent(app.world, entityID, value)
}

// GetComponent 从实体获取一个组件。
func GetComponent[T any](app *Application, entityID world.EntityID) (T, bool) {
	return world.GetComponent[T](app.world, entityID)
}

// HasComponent 检查实体是否有某个组件。
func HasComponent[T any](app *Application, entityID world.EntityID) bool {
	return world.HasComponent[T](app.world, entityID)
}

// RemoveComponent 从实体移除一个组件。
func RemoveComponent[T any](app *Application, entityID world.EntityID) bool {
	return world.RemoveComponent[T](app.world, entityID)
}

// RegisterResource 注册资源类型。
func RegisterResource[T any](app *Application) resource.ID {
	return world.RegisterResource[T](app.world)
}

// SetResource 设置资源值。
func SetResource[T any](app *Application, value T) bool {
	return world.SetResource(app.world, value)
}

// GetResource 获取资源值。
func GetResource[T any](app *Application) (T, bool) {
	return world.GetResource[T](app.world)
}

// HasResource 检查资源是否存在。
func HasResource[T any](app *Application) bool {
	return world.HasResource[T](app.world)
}

// RemoveResource 移除资源。
func RemoveResource[T any](app *Application) bool {
	return world.RemoveResource[T](app.world)
}
