package command

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/world"
	"testing"
)

func TestCommandsPool(t *testing.T) {
	cmd1 := AcquireCommands(world.Tick(1))
	if cmd1 == nil {
		t.Fatal("AcquireCommands returned nil")
	}
	
	cmd1.Spawn()
	cmd1.Spawn()
	
	if len(cmd1.commands) != 2 {
		t.Errorf("Expected 2 commands, got %d", len(cmd1.commands))
	}
	
	ReleaseCommands(cmd1)
	
	cmd2 := AcquireCommands(world.Tick(2))
	if cmd2 == nil {
		t.Fatal("AcquireCommands returned nil after release")
	}
	
	if len(cmd2.commands) != 0 {
		t.Errorf("Expected 0 commands after reacquire, got %d", len(cmd2.commands))
	}
	
	if cmd2.baseTick != world.Tick(2) {
		t.Errorf("Expected baseTick 2, got %d", cmd2.baseTick)
	}
	
	ReleaseCommands(cmd2)
}

func TestSpawnCommandPool(t *testing.T) {
	cmd1 := AcquireSpawnCommand()
	if cmd1 == nil {
		t.Fatal("AcquireSpawnCommand returned nil")
	}
	
	cmd1.EntityID = world.EntityID{Index: 1, Generation: 1}
	cmd1.Components[component.ID(1)] = "test"
	
	ReleaseSpawnCommand(cmd1)
	
	cmd2 := AcquireSpawnCommand()
	
	if len(cmd2.Components) != 0 {
		t.Errorf("Expected empty Components map, got %d items", len(cmd2.Components))
	}
	
	ReleaseSpawnCommand(cmd2)
}

func BenchmarkCommandsPooled(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cmd := AcquireCommands(world.Tick(1))
			cmd.Spawn()
			cmd.Spawn()
			ReleaseCommands(cmd)
		}
	})
}

func BenchmarkCommandsNonPooled(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cmd := NewCommands(world.Tick(1))
			cmd.Spawn()
			cmd.Spawn()
			_ = cmd
		}
	})
}
