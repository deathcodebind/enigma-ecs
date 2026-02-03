package ecs

import (
	"testing"
)

// 测试资源
type TestResource struct {
	Value int
}

type AnotherResource struct {
	Name string
}

func TestResourceCRUD(t *testing.T) {
	app := NewApplication()

	// Test Create/Insert - RegisterResource and SetResource
	t.Run("Create and Set", func(t *testing.T) {
		RegisterResource[TestResource](app)
		res := TestResource{Value: 42}
		
		if !SetResource(app, res) {
			t.Fatal("Failed to set resource")
		}
	})

	// Test Read - GetResource
	t.Run("Read", func(t *testing.T) {
		res, ok := GetResource[TestResource](app)
		if !ok {
			t.Fatal("Failed to get resource")
		}
		if res.Value != 42 {
			t.Errorf("Expected value 42, got %d", res.Value)
		}
	})

	// Test Has
	t.Run("Has", func(t *testing.T) {
		if !HasResource[TestResource](app) {
			t.Error("Resource should exist")
		}
		if HasResource[AnotherResource](app) {
			t.Error("AnotherResource should not exist")
		}
	})

	// Test Update - SetResource again with new value
	t.Run("Update", func(t *testing.T) {
		newRes := TestResource{Value: 100}
		if !SetResource(app, newRes) {
			t.Fatal("Failed to update resource")
		}
		
		res, ok := GetResource[TestResource](app)
		if !ok {
			t.Fatal("Failed to get updated resource")
		}
		if res.Value != 100 {
			t.Errorf("Expected value 100, got %d", res.Value)
		}
	})

	// Test Delete - RemoveResource
	t.Run("Delete", func(t *testing.T) {
		if !RemoveResource[TestResource](app) {
			t.Fatal("Failed to remove resource")
		}
		
		if HasResource[TestResource](app) {
			t.Error("Resource should not exist after removal")
		}
		
		_, ok := GetResource[TestResource](app)
		if ok {
			t.Error("Should not be able to get removed resource")
		}
	})

	// Test multiple resources
	t.Run("Multiple Resources", func(t *testing.T) {
		RegisterResource[TestResource](app)
		RegisterResource[AnotherResource](app)
		
		SetResource(app, TestResource{Value: 1})
		SetResource(app, AnotherResource{Name: "test"})
		
		if !HasResource[TestResource](app) {
			t.Error("TestResource should exist")
		}
		if !HasResource[AnotherResource](app) {
			t.Error("AnotherResource should exist")
		}
		
		res1, ok1 := GetResource[TestResource](app)
		res2, ok2 := GetResource[AnotherResource](app)
		
		if !ok1 || !ok2 {
			t.Fatal("Failed to get resources")
		}
		if res1.Value != 1 {
			t.Errorf("Expected TestResource.Value = 1, got %d", res1.Value)
		}
		if res2.Name != "test" {
			t.Errorf("Expected AnotherResource.Name = test, got %s", res2.Name)
		}
	})
}

func TestTimeResource(t *testing.T) {
	// Create application with default plugins (includes TimePlugin)
	builder := NewApplicationBuilder().AddPlugins(DefaultPlugins()...)
	app := builder.Build()
	
	// Run startup stage to initialize TimePlugin resources
	startupStage := app.GetDispatcher().GetStage("startup")
	if startupStage != nil {
		app.GetDispatcher().UpdateWithStageName("startup")
	}
	
	// Time should be registered by TimePlugin during Build()
	if !HasResource[Time](app) {
		t.Fatal("Time resource should be registered by default")
	}
	
	time, ok := GetResource[Time](app)
	if !ok {
		t.Fatal("Failed to get Time resource")
	}
	
	// Initial time should be zero
	if time.ElapsedTime != 0 {
		t.Errorf("Expected ElapsedTime = 0, got %f", time.ElapsedTime)
	}
	if time.FrameCount != 0 {
		t.Errorf("Expected FrameCount = 0, got %d", time.FrameCount)
	}
}
