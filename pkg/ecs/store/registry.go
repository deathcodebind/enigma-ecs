package store

import (
	"enigma-ecs/pkg/ecs/component"
	"reflect"
	"sync"
)

// ComponentRegistry manages the registration of component types using generics.
// It provides type-safe component registration without exposing reflect.Type directly.
// Optimized with fine-grained locking for better concurrent performance.
type ComponentRegistry struct {
	// 细粒度锁：分离不同数据的访问
	typeMapMu sync.RWMutex // 保护 typeToComponents (读多写少)
	tagMu     sync.RWMutex // 保护 tagTypes 和 tagIDs (读多写少)
	
	typeRegistry     *component.TypeRegistry
	typeToComponents map[string]component.ID
	tagTypes         map[string]bool
	tagIDs           map[component.ID]struct{}
}

// NewComponentRegistry creates a new component registry.
func NewComponentRegistry(typeRegistry *component.TypeRegistry) *ComponentRegistry {
	return &ComponentRegistry{
		typeRegistry:     typeRegistry,
		typeToComponents: make(map[string]component.ID),
		tagTypes:         make(map[string]bool),
		tagIDs:           make(map[component.ID]struct{}),
	}
}

// Register registers a component type and returns its ID.
// Must be called once per component type before using it.
func Register[T any]() component.ID {
	return globalRegistry.register((*T)(nil))
}

// RegisterTag registers a tag component type and returns its ID.
// Tag components are marker-only and store no data.
func RegisterTag[T any]() component.ID {
	return globalRegistry.registerTag((*T)(nil))
}

// GetID returns the component ID for a given type.
// Returns 0 if the type is not registered.
func GetID[T any]() component.ID {
	return globalRegistry.getID((*T)(nil))
}

// IsTagID returns true if the component ID is registered as a tag component.
func IsTagID(id component.ID) bool {
	return globalRegistry.isTagByID(id)
}

// Internal registry operations
func (cr *ComponentRegistry) register(ptr interface{}) component.ID {
	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	// 先尝试读锁快速路径
	cr.typeMapMu.RLock()
	if id, exists := cr.typeToComponents[key]; exists {
		cr.typeMapMu.RUnlock()
		// 检查是否是 tag
		cr.tagMu.RLock()
		isTag := cr.tagTypes[key]
		cr.tagMu.RUnlock()
		if isTag {
			cr.tagMu.Lock()
			cr.tagIDs[id] = struct{}{}
			cr.tagMu.Unlock()
		}
		return id
	}
	cr.typeMapMu.RUnlock()

	// 慢速路径：需要注册
	cr.typeMapMu.Lock()
	defer cr.typeMapMu.Unlock()
	
	// 双重检查
	if id, exists := cr.typeToComponents[key]; exists {
		return id
	}

	id := cr.typeRegistry.Register(t)
	cr.typeToComponents[key] = id
	
	cr.tagMu.RLock()
	isTag := cr.tagTypes[key]
	cr.tagMu.RUnlock()
	
	if isTag {
		cr.tagMu.Lock()
		cr.tagIDs[id] = struct{}{}
		cr.tagMu.Unlock()
	}
	return id
}

func (cr *ComponentRegistry) registerTag(ptr interface{}) component.ID {
	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	// 标记为 tag
	cr.tagMu.Lock()
	cr.tagTypes[key] = true
	cr.tagMu.Unlock()
	
	// 检查是否已注册
	cr.typeMapMu.RLock()
	id, exists := cr.typeToComponents[key]
	cr.typeMapMu.RUnlock()
	
	if exists {
		cr.tagMu.Lock()
		cr.tagIDs[id] = struct{}{}
		cr.tagMu.Unlock()
		cr.typeRegistry.RegisterTag(t)
		return id
	}

	// 注册新类型
	id = cr.typeRegistry.RegisterTag(t)
	
	cr.typeMapMu.Lock()
	cr.typeToComponents[key] = id
	cr.typeMapMu.Unlock()
	
	cr.tagMu.Lock()
	cr.tagIDs[id] = struct{}{}
	cr.tagMu.Unlock()
	
	return id
}

func (cr *ComponentRegistry) getID(ptr interface{}) component.ID {
	t := reflect.TypeOf(ptr).Elem()
	key := t.String()

	cr.typeMapMu.RLock()
	defer cr.typeMapMu.RUnlock()
	
	if id, exists := cr.typeToComponents[key]; exists {
		return id
	}

	return 0
}

func (cr *ComponentRegistry) isTagByID(id component.ID) bool {
	cr.tagMu.RLock()
	defer cr.tagMu.RUnlock()
	_, ok := cr.tagIDs[id]
	return ok
}

// GetTypeRegistry returns the underlying type registry.
// This allows other systems to build archetype storage aligned with the global registry.
func (cr *ComponentRegistry) GetTypeRegistry() *component.TypeRegistry {
	return cr.typeRegistry
}

// Global registry
var globalRegistry = NewComponentRegistry(component.NewTypeRegistry())

// SetGlobalRegistry replaces the global component registry.
// Useful for testing or custom initialization.
func SetGlobalRegistry(cr *ComponentRegistry) {
	globalRegistry = cr
}

// GetGlobalRegistry returns the global component registry.
func GetGlobalRegistry() *ComponentRegistry {
	return globalRegistry
}
