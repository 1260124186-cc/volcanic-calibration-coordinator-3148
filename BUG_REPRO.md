# 修复前故障复现（Docker）

## 项目与标准命令
服务项目使用 Go HTTP 入口。标准构建命令为 `go build ./...`，标准测试命令为 `go test ./...`。

## 环境构建与编译
当前平台的镜像构建使用 `golang:1.26.2` 基础镜像，容器内执行 `go build ./...`。Bug 环境本地编译通过。

## 故障触发步骤
1. 启动校准服务。
2. 通过 `GET /healthz` 对活动校准批次执行相关操作。
3. 执行：

```text
go test -count=1 -run TestClosedSubscriptionClosesStream ./internal/workflow
```

## 实际错误输出

```text
closed subscription did not close its stream
```

## 期望行为
关闭事件订阅后应释放监听资源并关闭订阅通道。
