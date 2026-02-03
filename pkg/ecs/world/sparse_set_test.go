package world

import "testing"

func TestSparseSet_AddContainsLen(t *testing.T) {
	set := NewSparseSet()
	id := EntityID{Index: 1, Generation: 1}

	if set.Len() != 0 {
		t.Fatalf("expected len 0, got %d", set.Len())
	}
	if !set.Add(id, Tick(1)) {
		t.Fatal("expected add to succeed")
	}
	if set.Len() != 1 {
		t.Fatalf("expected len 1, got %d", set.Len())
	}
	if !set.Contains(id) {
		t.Fatal("expected contains true")
	}
	if set.Add(id, Tick(1)) {
		t.Fatal("expected duplicate add to fail")
	}
}

func TestSparseSet_GetDenseIndex(t *testing.T) {
	set := NewSparseSet()
	id := EntityID{Index: 42, Generation: 7}
	set.Add(id, Tick(1))

	idx, ok := set.GetDenseIndex(id)
	if !ok {
		t.Fatal("expected dense index to be found")
	}
	if idx != 0 {
		t.Fatalf("expected dense index 0, got %d", idx)
	}
}

func TestSparseSet_RemoveSwap(t *testing.T) {
	set := NewSparseSet()
	id1 := EntityID{Index: 1, Generation: 1}
	id2 := EntityID{Index: 2, Generation: 1}
	id3 := EntityID{Index: 3, Generation: 1}

	set.Add(id1, Tick(1))
	set.Add(id2, Tick(1))
	set.Add(id3, Tick(1))

	if !set.Remove(id2, Tick(2)) {
		t.Fatal("expected remove to succeed")
	}
	if set.Contains(id2) {
		t.Fatal("expected removed entity to be absent")
	}
	if set.Len() != 2 {
		t.Fatalf("expected len 2, got %d", set.Len())
	}

	if !set.Contains(id1) || !set.Contains(id3) {
		t.Fatal("expected remaining entities to be present")
	}
}

func TestSparseSet_GenerationMismatch(t *testing.T) {
	set := NewSparseSet()
	id := EntityID{Index: 5, Generation: 1}
	set.Add(id, Tick(1))

	stale := EntityID{Index: 5, Generation: 2}
	if set.Contains(stale) {
		t.Fatal("expected generation mismatch to be absent")
	}
	if _, ok := set.GetDenseIndex(stale); ok {
		t.Fatal("expected generation mismatch to not resolve")
	}
	if set.Remove(stale, Tick(2)) {
		t.Fatal("expected remove with generation mismatch to fail")
	}
}

func TestSparseSet_DenseCopy(t *testing.T) {
	set := NewSparseSet()
	id := EntityID{Index: 9, Generation: 1}
	set.Add(id, Tick(1))

	d := set.Dense()
	if len(d) != 1 || d[0] != id {
		t.Fatal("expected dense slice to contain entity")
	}
	if &d[0] == &set.Dense()[0] {
		t.Fatal("expected dense to return a copy")
	}
}

func TestSparseSet_GetChangeTick(t *testing.T) {
	set := NewSparseSet()
	if set.GetChangeTick() != Tick(0) {
		t.Fatal("expected initial changeTick to be 0")
	}

	id := EntityID{Index: 1, Generation: 1}
	set.Add(id, Tick(5))
	if set.GetChangeTick() != Tick(5) {
		t.Fatalf("expected changeTick to be 5, got %d", set.GetChangeTick())
	}

	set.Remove(id, Tick(10))
	if set.GetChangeTick() != Tick(10) {
		t.Fatalf("expected changeTick to be 10, got %d", set.GetChangeTick())
	}
}
