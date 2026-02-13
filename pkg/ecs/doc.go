// Package ecs 提供Entity Component System的核心功能
//
// 这个包包含ECS的基础组件：
// - world: 实体和组件的存储
// - component: 组件注册和管理
// - system: 系统执行框架
// - command: 延迟命令执行
// - query: 实体查询功能
// - event: 事件系统
//
// Application和Plugin系统已移至 enigma-ecs/pkg/app 包
package ecs
