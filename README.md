# grpc-gray-demo

## 环境

- Go 1.26+
- protoc
- protoc-gen-go
- protoc-gen-go-grpc

## 安装 protobuf 插件

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## 生成 proto

```bash
make proto
```

## 下载依赖

```bash
go mod tidy
```

## 启动服务

终端1:

```bash
make run-v1
```

终端2:

```bash
make run-v2
```

终端3:

```bash
make run-client
```

## 灰度逻辑

- uid % 100 < 20
- 走 v2
- 其余走 v1
