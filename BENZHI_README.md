# volcanic-calibration-coordinator__005 Docker 交付说明

## 项目概览
- Volcanic Calibration Coordinator is a self-contained Go HTTP service for field scientists who prepare calibration runs from volcano monitoring instruments. A scientist opens a run,
- Go module: `example.com/volcanic-calibration-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/calibrationd
```

## Docker 构建

```bash
./build_benzhi_docker.sh volcanic-calibration-coordinator__005-benzhi linux/amd64
docker run --rm -it volcanic-calibration-coordinator__005-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `42`, `43`, `44`, `18081`
