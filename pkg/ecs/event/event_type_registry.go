package event

import (
	"reflect"
	"sync"
)

// EventTypeRegistry 维护运行时事件类型名与反射类型的映射
type EventTypeRegistry struct {
	mu        sync.RWMutex
	typeNames map[reflect.Type]string // Go反射类型 -> 事件类型名
	types     map[string]reflect.Type  // 事件类型名 -> Go反射类型
}

var globalEventTypeRegistry = &EventTypeRegistry{
	typeNames: make(map[reflect.Type]string),
	types:     make(map[string]reflect.Type),
}

// RegisterEventType 注册一个事件类型，获取其运行时名称
// 返回该事件类型的名称
func RegisterEventType[T any](prototype T) string {
	var zero T
	t := reflect.TypeOf(zero)
	
	globalEventTypeRegistry.mu.Lock()
	defer globalEventTypeRegistry.mu.Unlock()

	// 如果已注册，直接返回
	if name, exists := globalEventTypeRegistry.typeNames[t]; exists {
		return name
	}

	// 使用完整的包路径 + 类型名作为事件类型名
	name := t.PkgPath() + "." + t.Name()
	globalEventTypeRegistry.typeNames[t] = name
	globalEventTypeRegistry.types[name] = t

	return name
}

// RegisterEventTypeByName 使用自定义名称注册事件类型
func RegisterEventTypeByName[T any](customName string) string {
	var zero T
	t := reflect.TypeOf(zero)
	
	globalEventTypeRegistry.mu.Lock()
	defer globalEventTypeRegistry.mu.Unlock()

	globalEventTypeRegistry.typeNames[t] = customName
	globalEventTypeRegistry.types[customName] = t

	return customName
}

// GetEventTypeName 获取事件类型的注册名称
func GetEventTypeName[T any](prototype T) string {
	var zero T
	t := reflect.TypeOf(zero)
	
	globalEventTypeRegistry.mu.RLock()
	defer globalEventTypeRegistry.mu.RUnlock()

	if name, exists := globalEventTypeRegistry.typeNames[t]; exists {
		return name
	}

	// 未注册时使用默认名称
	return t.PkgPath() + "." + t.Name()
}

// GetEventType 根据类型名获取反射类型
func GetEventType(typeName string) reflect.Type {
	globalEventTypeRegistry.mu.RLock()
	defer globalEventTypeRegistry.mu.RUnlock()

	return globalEventTypeRegistry.types[typeName]
}

// ListEventTypes 返回所有已注册的事件类型名
func ListEventTypes() []string {
	globalEventTypeRegistry.mu.RLock()
	defer globalEventTypeRegistry.mu.RUnlock()

	names := make([]string, 0, len(globalEventTypeRegistry.types))
	for name := range globalEventTypeRegistry.types {
		names = append(names, name)
	}
	return names
}
