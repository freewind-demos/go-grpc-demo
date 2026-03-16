# Go gRPC Demo

本 Demo 展示如何使用 Go 语言实现 gRPC 服务和客户端，包含完整的 CRUD 操作和双向流式通信。

## 核心概念

### 1. Protocol Buffers
gRPC 使用 Protocol Buffers (protobuf) 作为接口定义语言和数据序列化格式，相比 JSON 更高效、更紧凑。

### 2. gRPC 服务定义
使用 `service` 关键字定义 RPC 服务方法：
- **简单 RPC**: 单请求单响应
- **服务器流式 RPC**: 单请求多响应
- **客户端流式 RPC**: 多请求单响应
- **双向流式 RPC**: 多请求多响应

### 3. 生成 Go 代码
使用 `protoc` 和 `protoc-gen-go-grpc` 插件生成 Go 代码：
```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       user.proto
```

## 核心功能

### 用户管理 (CRUD)
- `GetUser`: 根据 ID 获取用户
- `CreateUser`: 创建新用户
- `ListUsers`: 分页列出用户

### 双向流式
- `Chat`: 客户端和服务端可以同时发送消息

## 运行

### 1. 安装依赖
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go mod init github.com/freewind-demos/go-grpc-demo
go mod tidy
```

### 2. 生成 protobuf 代码
```bash
mkdir proto
# 将生成的 .pb.go 文件放到 proto 目录
```

### 3. 启动服务端
```bash
go run server.go
```

### 4. 运行客户端（新终端）
```bash
go run client.go
```

## 文件结构

```
go-grpc-demo/
├── user.proto     # Protocol Buffers 定义
├── server.go     # gRPC 服务端
├── client.go     # gRPC 客户端
└── README.md     # 本文件
```
