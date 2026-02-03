package ecs

import "time"

// Time 是全局时间资源，存储帧间隔和累计时间
type Time struct {
	// DeltaTime 上一帧的持续时间（秒）
	DeltaTime float64
	// ElapsedTime 应用启动以来的累计时间（秒）
	ElapsedTime float64
	// FrameCount 总帧数
	FrameCount uint64
	// lastFrameTime 上一帧的时间点（内部使用）
	lastFrameTime time.Time
	// startTime 应用启动时间（内部使用）
	startTime time.Time
}

// NewTime 创建一个新的时间资源
func NewTime() *Time {
	now := time.Now()
	return &Time{
		DeltaTime:     0,
		ElapsedTime:   0,
		FrameCount:    0,
		lastFrameTime: now,
		startTime:     now,
	}
}

// Update 更新时间信息，应该在每帧开始时调用
func (t *Time) Update() {
	now := time.Now()
	
	// 计算 delta time
	if t.FrameCount > 0 {
		t.DeltaTime = now.Sub(t.lastFrameTime).Seconds()
	} else {
		t.DeltaTime = 0
	}
	
	// 更新累计时间
	t.ElapsedTime = now.Sub(t.startTime).Seconds()
	
	// 更新帧计数
	t.FrameCount++
	
	// 更新上一帧时间
	t.lastFrameTime = now
}

// DeltaTimeMillis 返回以毫秒为单位的 delta time
func (t *Time) DeltaTimeMillis() float64 {
	return t.DeltaTime * 1000.0
}
