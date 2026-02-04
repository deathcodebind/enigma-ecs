package ecs

import (
	"github.com/go-gl/mathgl/mgl32"
)

// Transform 组件：定义实体的位置、旋转和缩放
// 这是 ECS 中最基础的空间组件
type Transform struct {
	Position mgl32.Vec3 // 位置
	Rotation mgl32.Quat // 旋转（四元数）
	Scale    mgl32.Vec3 // 缩放
}

// NewTransform 创建默认 Transform（位置原点，无旋转，缩放1）
func NewTransform() Transform {
	return Transform{
		Position: mgl32.Vec3{0, 0, 0},
		Rotation: mgl32.QuatIdent(),
		Scale:    mgl32.Vec3{1, 1, 1},
	}
}

// NewTransformAt 创建指定位置的 Transform
func NewTransformAt(x, y, z float32) Transform {
	return Transform{
		Position: mgl32.Vec3{x, y, z},
		Rotation: mgl32.QuatIdent(),
		Scale:    mgl32.Vec3{1, 1, 1},
	}
}

// GetMatrix 计算变换矩阵（用于渲染）
// 矩阵顺序：Scale -> Rotate -> Translate
func (t *Transform) GetMatrix() mgl32.Mat4 {
	translation := mgl32.Translate3D(t.Position.X(), t.Position.Y(), t.Position.Z())
	rotation := t.Rotation.Mat4()
	scale := mgl32.Scale3D(t.Scale.X(), t.Scale.Y(), t.Scale.Z())
	
	// TRS 顺序
	return translation.Mul4(rotation).Mul4(scale)
}

// Translate 平移
func (t *Transform) Translate(dx, dy, dz float32) {
	t.Position = t.Position.Add(mgl32.Vec3{dx, dy, dz})
}

// RotateX 绕 X 轴旋转（角度）
func (t *Transform) RotateX(degrees float32) {
	radians := mgl32.DegToRad(degrees)
	q := mgl32.QuatRotate(radians, mgl32.Vec3{1, 0, 0})
	t.Rotation = t.Rotation.Mul(q)
}

// RotateY 绕 Y 轴旋转（角度）
func (t *Transform) RotateY(degrees float32) {
	radians := mgl32.DegToRad(degrees)
	q := mgl32.QuatRotate(radians, mgl32.Vec3{0, 1, 0})
	t.Rotation = t.Rotation.Mul(q)
}

// RotateZ 绕 Z 轴旋转（角度）
func (t *Transform) RotateZ(degrees float32) {
	radians := mgl32.DegToRad(degrees)
	q := mgl32.QuatRotate(radians, mgl32.Vec3{0, 0, 1})
	t.Rotation = t.Rotation.Mul(q)
}

// LookAt 让 Transform 看向目标点（用于 Camera）
func (t *Transform) LookAt(target mgl32.Vec3, up mgl32.Vec3) {
	forward := target.Sub(t.Position).Normalize()
	right := forward.Cross(up).Normalize()
	actualUp := right.Cross(forward)
	
	// 从方向向量构建四元数
	m := mgl32.Mat4{
		right.X(), right.Y(), right.Z(), 0,
		actualUp.X(), actualUp.Y(), actualUp.Z(), 0,
		-forward.X(), -forward.Y(), -forward.Z(), 0,
		0, 0, 0, 1,
	}
	t.Rotation = mgl32.Mat4ToQuat(m)
}

// Forward 获取前方向量（局部坐标系）
func (t *Transform) Forward() mgl32.Vec3 {
	return t.Rotation.Rotate(mgl32.Vec3{0, 0, -1})
}

// Right 获取右方向量（局部坐标系）
func (t *Transform) Right() mgl32.Vec3 {
	return t.Rotation.Rotate(mgl32.Vec3{1, 0, 0})
}

// Up 获取上方向量（局部坐标系）
func (t *Transform) Up() mgl32.Vec3 {
	return t.Rotation.Rotate(mgl32.Vec3{0, 1, 0})
}
