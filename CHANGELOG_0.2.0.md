# CHANGELOG v0.2.0

日期：2026-02-04

## 新增
- 有序插件系统与预注册资源
- 渲染管线基础流程（Extract/Prepare/Queue/Render）
- 基准测试（实体创建、组件添加、组件读取）

## 修复
- Startup 阶段串行执行与主线程窗口初始化
- Window 资源强引用避免 GC 回收
- RenderSurface SwapChain 获取与 Present 逻辑
- 相机提取与渲染视图流程
- 主循环事件轮询与窗口关闭处理

## 兼容性
- 版本号更新为 v0.2.0
