package archetype

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/types"
	"testing"
)

// MockComponent is a test component
type MockComponent struct {
	Value int
	Name  string
}

// TestComponentColumn tests the ComponentColumn data structure
func TestComponentColumn(t *testing.T) {
	col := NewComponentColumn(nil)

	// Test append
	comp1 := &MockComponent{Value: 10, Name: "comp1"}
	pos1 := col.Append(comp1)
	if pos1 != 0 {
		t.Fatalf("expected pos 0, got %d", pos1)
	}

	comp2 := &MockComponent{Value: 20, Name: "comp2"}
	pos2 := col.Append(comp2)
	if pos2 != 1 {
		t.Fatalf("expected pos 1, got %d", pos2)
	}

	// Test get
	retrieved := col.Get(0)
	if retrieved != comp1 {
		t.Fatal("expected retrieved component to match")
	}

	// Test set
	comp1Updated := &MockComponent{Value: 15, Name: "comp1_updated"}
	if !col.Set(0, comp1Updated) {
		t.Fatal("expected set to succeed")
	}
	if col.Get(0) != comp1Updated {
		t.Fatal("expected updated component")
	}

	// Test len
	if col.Len() != 2 {
		t.Fatalf("expected len 2, got %d", col.Len())
	}
}

// TestArchetypeCreation tests Archetype creation and hashing
func TestArchetypeCreation(t *testing.T) {
	arch1 := NewArchetype([]component.ID{1, 2, 3})
	arch2 := NewArchetype([]component.ID{3, 1, 2})

	// Should have same hash due to sorting
	if arch1.Hash() != arch2.Hash() {
		t.Fatal("expected same hash for same component set")
	}

	// Should have same component IDs in sorted order
	if len(arch1.ComponentIDs) != 3 {
		t.Fatalf("expected 3 components, got %d", len(arch1.ComponentIDs))
	}

	// Test Contains
	if !arch1.Contains(2) {
		t.Fatal("expected archetype to contain component 2")
	}
	if arch1.Contains(99) {
		t.Fatal("expected archetype to not contain component 99")
	}
}

// TestStorageBasic tests basic Storage operations with SparseSet binding
func TestStorageBasic(t *testing.T) {
	// Create an archetype with components 1, 2, 3
	arch := NewArchetype([]component.ID{1, 2, 3})
	storage := NewStorage(arch, component.NewTypeRegistry())

	// Create test entities
	entity1 := types.EntityID{Index: 10, Generation: 1}
	entity2 := types.EntityID{Index: 20, Generation: 1}

	// Create component data
	comps1 := map[component.ID]interface{}{
		1: &MockComponent{Value: 100, Name: "e1_comp1"},
		2: &MockComponent{Value: 101, Name: "e1_comp2"},
		3: &MockComponent{Value: 102, Name: "e1_comp3"},
	}

	comps2 := map[component.ID]interface{}{
		1: &MockComponent{Value: 200, Name: "e2_comp1"},
		2: &MockComponent{Value: 201, Name: "e2_comp2"},
		3: &MockComponent{Value: 202, Name: "e2_comp3"},
	}

	// Add entities
	if !storage.Add(entity1, types.Tick(1), comps1) {
		t.Fatal("expected add entity1 to succeed")
	}

	if !storage.Add(entity2, types.Tick(1), comps2) {
		t.Fatal("expected add entity2 to succeed")
	}

	// Verify count
	if storage.Len() != 2 {
		t.Fatalf("expected 2 entities, got %d", storage.Len())
	}

	// Verify entities list
	entities := storage.Entities()
	if len(entities) != 2 {
		t.Fatalf("expected 2 entities in list, got %d", len(entities))
	}

	// Test GetComponent
	comp1 := storage.GetComponent(entity1, 1)
	if comp1 == nil {
		t.Fatal("expected component to be found")
	}
	mockComp := comp1.(*MockComponent)
	if mockComp.Value != 100 {
		t.Fatalf("expected value 100, got %d", mockComp.Value)
	}

	// Test Contains
	if !storage.Contains(entity1) {
		t.Fatal("expected storage to contain entity1")
	}

	if storage.Contains(types.EntityID{Index: 99, Generation: 1}) {
		t.Fatal("expected storage to not contain unknown entity")
	}

	// Test Remove
	if !storage.Remove(entity1, types.Tick(2)) {
		t.Fatal("expected remove to succeed")
	}

	if storage.Len() != 1 {
		t.Fatalf("expected 1 entity after removal, got %d", storage.Len())
	}

	if storage.Contains(entity1) {
		t.Fatal("expected entity1 to be removed")
	}
}

// TestArchetypeStorageMultiArchetype tests managing multiple archetypes
func TestArchetypeStorageMultiArchetype(t *testing.T) {
	componentReg := component.NewTypeRegistry()
	arcStorage := NewArchetypeStorage(componentReg)

	// Create entities with different component combinations
	entity1 := types.EntityID{Index: 1, Generation: 1}
	entity2 := types.EntityID{Index: 2, Generation: 1}
	entity3 := types.EntityID{Index: 3, Generation: 1}

	// Entity 1: components {1, 2}
	components1 := map[component.ID]interface{}{
		1: &MockComponent{Value: 10, Name: "e1c1"},
		2: &MockComponent{Value: 11, Name: "e1c2"},
	}

	// Entity 2: components {1, 2, 3}
	components2 := map[component.ID]interface{}{
		1: &MockComponent{Value: 20, Name: "e2c1"},
		2: &MockComponent{Value: 21, Name: "e2c2"},
		3: &MockComponent{Value: 22, Name: "e2c3"},
	}

	// Entity 3: components {1}
	components3 := map[component.ID]interface{}{
		1: &MockComponent{Value: 30, Name: "e3c1"},
	}

	// Add entities to different archetypes
	if !arcStorage.AddEntity(entity1, types.Tick(1), []component.ID{1, 2}, components1) {
		t.Fatal("expected add entity1 to succeed")
	}

	if !arcStorage.AddEntity(entity2, types.Tick(1), []component.ID{1, 2, 3}, components2) {
		t.Fatal("expected add entity2 to succeed")
	}

	if !arcStorage.AddEntity(entity3, types.Tick(1), []component.ID{1}, components3) {
		t.Fatal("expected add entity3 to succeed")
	}

	// Verify total entity count
	if arcStorage.EntityCount() != 3 {
		t.Fatalf("expected 3 total entities, got %d", arcStorage.EntityCount())
	}

	// Verify archetype count
	if arcStorage.StorageCount() != 3 {
		t.Fatalf("expected 3 archetypes, got %d", arcStorage.StorageCount())
	}

	// Test GetComponent across different storages
	comp := arcStorage.GetComponent(entity1, 1)
	if comp == nil {
		t.Fatal("expected component to be found for entity1")
	}
	if comp.(*MockComponent).Value != 10 {
		t.Fatalf("expected value 10, got %d", comp.(*MockComponent).Value)
	}

	comp = arcStorage.GetComponent(entity2, 3)
	if comp == nil {
		t.Fatal("expected component 3 to be found for entity2")
	}
	if comp.(*MockComponent).Value != 22 {
		t.Fatalf("expected value 22, got %d", comp.(*MockComponent).Value)
	}

	// Test query by archetype
	entities12 := arcStorage.EntitiesWithArchetype([]component.ID{1, 2})
	if len(entities12) != 1 {
		t.Fatalf("expected 1 entity with archetype {1,2}, got %d", len(entities12))
	}

	// Test SetComponent
	updatedComp := &MockComponent{Value: 99, Name: "updated"}
	if !arcStorage.SetComponent(entity1, 1, updatedComp) {
		t.Fatal("expected SetComponent to succeed")
	}

	comp = arcStorage.GetComponent(entity1, 1)
	if comp.(*MockComponent).Value != 99 {
		t.Fatalf("expected value 99, got %d", comp.(*MockComponent).Value)
	}

	// Test RemoveEntity
	if !arcStorage.RemoveEntity(entity2, types.Tick(2)) {
		t.Fatal("expected RemoveEntity to succeed")
	}

	if arcStorage.EntityCount() != 2 {
		t.Fatalf("expected 2 entities after removal, got %d", arcStorage.EntityCount())
	}

	if arcStorage.EntityExists(entity2) {
		t.Fatal("expected entity2 to be removed")
	}
}

// TestSwapRemove tests the swap-remove pattern in ComponentColumn
func TestSwapRemove(t *testing.T) {
	col := NewComponentColumn(nil)

	comps := []*MockComponent{
		{Value: 10, Name: "c1"},
		{Value: 20, Name: "c2"},
		{Value: 30, Name: "c3"},
		{Value: 40, Name: "c4"},
	}

	for _, c := range comps {
		col.Append(c)
	}

	if col.Len() != 4 {
		t.Fatalf("expected len 4, got %d", col.Len())
	}

	// Remove middle element (index 1)
	col.RemoveSwap(1)

	if col.Len() != 3 {
		t.Fatalf("expected len 3 after remove, got %d", col.Len())
	}

	// The last element should now be at position 1
	remaining := col.Get(1)
	if remaining.(*MockComponent).Value != 40 {
		t.Fatalf("expected value 40 at position 1, got %d", remaining.(*MockComponent).Value)
	}
}
