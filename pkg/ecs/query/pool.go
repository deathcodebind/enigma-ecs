package query

import (
	"enigma-ecs/pkg/ecs/component"
	"enigma-ecs/pkg/ecs/store"
	"enigma-ecs/pkg/ecs/types"
	"sync"
)

// queryPool is a pool for Query objects to reduce GC pressure
var queryPool = sync.Pool{
	New: func() interface{} {
		return &Query{
			filter: Filter{
				withIDs:    make([]component.ID, 0, 8),
				withoutIDs: make([]component.ID, 0, 4),
			},
		}
	},
}

// AcquireQuery gets a Query object from the pool
func AcquireQuery(s *store.Store) *Query {
	q := queryPool.Get().(*Query)
	q.store = s
	q.filter.withIDs = q.filter.withIDs[:0]
	q.filter.withoutIDs = q.filter.withoutIDs[:0]
	return q
}

// ReleaseQuery returns a Query object to the pool
func ReleaseQuery(q *Query) {
	if q == nil {
		return
	}
	q.store = nil
	queryPool.Put(q)
}

// entityBufferPool is a pool for entity ID slices
var entityBufferPool = sync.Pool{
	New: func() interface{} {
		buf := make([]types.EntityID, 0, 128) // 预分配128个实体容量
		return &buf
	},
}

// AcquireEntityBuffer gets an entity ID buffer from the pool
func AcquireEntityBuffer() *[]types.EntityID {
	buf := entityBufferPool.Get().(*[]types.EntityID)
	*buf = (*buf)[:0] // 重置切片但保留底层数组
	return buf
}

// ReleaseEntityBuffer returns an entity ID buffer to the pool
func ReleaseEntityBuffer(buf *[]types.EntityID) {
	if buf == nil {
		return
	}
	
	// 如果容量过大，不放回池中，让 GC 回收
	if cap(*buf) > 1024 {
		return
	}
	
	entityBufferPool.Put(buf)
}

// filterPool is a pool for Filter objects
var filterPool = sync.Pool{
	New: func() interface{} {
		return &Filter{
			withIDs:    make([]component.ID, 0, 8),
			withoutIDs: make([]component.ID, 0, 4),
		}
	},
}

// AcquireFilter gets a Filter object from the pool
func AcquireFilter() *Filter {
	f := filterPool.Get().(*Filter)
	f.withIDs = f.withIDs[:0]
	f.withoutIDs = f.withoutIDs[:0]
	return f
}

// ReleaseFilter returns a Filter object to the pool
func ReleaseFilter(f *Filter) {
	if f == nil {
		return
	}
	filterPool.Put(f)
}
