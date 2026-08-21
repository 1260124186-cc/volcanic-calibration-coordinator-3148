# 修复前故障复现（Docker）

## 项目与标准命令
项目为火山校准协调服务。镜像使用当前机器的 arm64 平台构建。标准构建命令为 `docker build -f benzhi.Dockerfile -t go-volcanic-calibration-coordinator__009-bug:20260821 .`，服务入口为 `go run ./cmd/calibrationd`。

## 环境构建与编译
Docker 镜像构建成功，容器内 `go version` 输出 `go version go1.26.2 linux/arm64`，容器内 `go build ./...` 成功。

## 故障触发步骤
在项目目录执行：

```text
go test -count=1 -run TestCanceledReadReturnsCancellationInsteadOfNotFound ./internal/api
```

## 实际错误输出
```text
--- FAIL: TestCanceledReadReturnsCancellationInsteadOfNotFound (0.00s)
    candidate_test.go:19: GET /api/calibration-runs/{id} returned 404 for canceled request, want 400
FAIL
FAIL	example.com/volcanic-calibration-coordinator/internal/api	0.002s
```

## 期望行为
定向场景应完成对应的校准工作流，服务不应丢失有效状态、误报资源不存在、遗留活动批次或因订阅断开而崩溃。
