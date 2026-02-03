package command

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/world"
	"sync"
)

// commandsPool is a pool for Commands objects to reduce GC pressure
var commandsPool = sync.Pool{
	New: func() interface{} {
		return &Commands{
			commands: make([]Command, 0, 64), // 预分配64个命令的容量
		}
	},
}

// AcquireCommands gets a Commands object from the pool
func AcquireCommands(baseTick world.Tick) *Commands {
	cmd := commandsPool.Get().(*Commands)
	cmd.baseTick = baseTick
	cmd.nextID.Store(0)
	cmd.commands = cmd.commands[:0] // 重置切片但保留底层数组
	return cmd
}

// ReleaseCommands returns a Commands object to the pool
func ReleaseCommands(cmd *Commands) {
	if cmd == nil {
		return
	}
	
	// 清理引用，避免内存泄漏
	for i := range cmd.commands {
		cmd.commands[i] = nil
	}
	cmd.commands = cmd.commands[:0]
	
	commandsPool.Put(cmd)
}

// commandPool is a pool for individual command objects
type commandPool[T any] struct {
	pool sync.Pool
}

func newCommandPool[T any](newFunc func() *T) *commandPool[T] {
	return &commandPool[T]{
		pool: sync.Pool{
			New: func() interface{} {
				return newFunc()
			},
		},
	}
}

func (cp *commandPool[T]) Get() *T {
	return cp.pool.Get().(*T)
}

func (cp *commandPool[T]) Put(cmd *T) {
	cp.pool.Put(cmd)
}

// Pre-defined command pools for common command types
var (
	spawnCommandPool = newCommandPool(func() *SpawnCommand {
		return &SpawnCommand{
			Components: make(map[component.ID]interface{}, 8),
		}
	})
	
	despawnCommandPool = newCommandPool(func() *DespawnCommand {
		return &DespawnCommand{}
	})
	
	addComponentCommandPool = newCommandPool(func() *AddComponentCommand {
		return &AddComponentCommand{}
	})
	
	removeComponentCommandPool = newCommandPool(func() *RemoveComponentCommand {
		return &RemoveComponentCommand{}
	})
	
	setComponentCommandPool = newCommandPool(func() *SetComponentCommand {
		return &SetComponentCommand{}
	})
)

// AcquireSpawnCommand gets a SpawnCommand from the pool
func AcquireSpawnCommand() *SpawnCommand {
	cmd := spawnCommandPool.Get()
	// 清空 map 但保留底层存储
	for k := range cmd.Components {
		delete(cmd.Components, k)
	}
	cmd.ComponentIDs = cmd.ComponentIDs[:0]
	return cmd
}

// ReleaseSpawnCommand returns a SpawnCommand to the pool
func ReleaseSpawnCommand(cmd *SpawnCommand) {
	if cmd == nil {
		return
	}
	spawnCommandPool.Put(cmd)
}

// AcquireDespawnCommand gets a DespawnCommand from the pool
func AcquireDespawnCommand() *DespawnCommand {
	return despawnCommandPool.Get()
}

// ReleaseDespawnCommand returns a DespawnCommand to the pool
func ReleaseDespawnCommand(cmd *DespawnCommand) {
	if cmd == nil {
		return
	}
	despawnCommandPool.Put(cmd)
}

// AcquireAddComponentCommand gets an AddComponentCommand from the pool
func AcquireAddComponentCommand() *AddComponentCommand {
	return addComponentCommandPool.Get()
}

// ReleaseAddComponentCommand returns an AddComponentCommand to the pool
func ReleaseAddComponentCommand(cmd *AddComponentCommand) {
	if cmd == nil {
		return
	}
	cmd.Component = nil // 清理引用
	addComponentCommandPool.Put(cmd)
}

// AcquireRemoveComponentCommand gets a RemoveComponentCommand from the pool
func AcquireRemoveComponentCommand() *RemoveComponentCommand {
	return removeComponentCommandPool.Get()
}

// ReleaseRemoveComponentCommand returns a RemoveComponentCommand to the pool
func ReleaseRemoveComponentCommand(cmd *RemoveComponentCommand) {
	if cmd == nil {
		return
	}
	removeComponentCommandPool.Put(cmd)
}

// AcquireSetComponentCommand gets a SetComponentCommand from the pool
func AcquireSetComponentCommand() *SetComponentCommand {
	return setComponentCommandPool.Get()
}

// ReleaseSetComponentCommand returns a SetComponentCommand to the pool
func ReleaseSetComponentCommand(cmd *SetComponentCommand) {
	if cmd == nil {
		return
	}
	cmd.Component = nil // 清理引用
	setComponentCommandPool.Put(cmd)
}
