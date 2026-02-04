# 基准测试

## 运行命令

```
go test ./pkg/ecs -bench . -run ^$ -count=1 -benchtime=200ms
```

## 测试环境

- OS: macOS
- CPU: Apple M2
- Go: 1.25.1

## 结果

```
BenchmarkSpawnEntity-8             10000            201800 ns/op
BenchmarkAddComponents-8             456           1080212 ns/op
BenchmarkGetComponent-8          6307483                37.21 ns/op
```

## 说明

- 基准测试共享数据集，避免重复构建带来的偏差。
- `BenchmarkAddComponents` 会在同一批实体上重复添加组件，主要衡量写入与迁移成本。
