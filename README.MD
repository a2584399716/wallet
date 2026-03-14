# Go 钱包服务 (Wallet Service)

一个基于 Go 语言编写的简单、轻量且**并发安全**的纯内存钱包服务。本项目提供了 RESTful 和 gRPC API，支持创建钱包、查询余额、充值以及在不同钱包间安全地进行资金转账。

## 🚀 功能特性 (Features)

- **RESTful API**: 提供标准的 HTTP 接口进行钱包管理。
- **gRPC API **: 实现了完整的 gRPC 服务，并与 REST API **共享同一套底层核心业务逻辑**。
- **纯内存存储**: 零外部依赖，使用 Go 原生的并发安全字典 (`sync.Map`) 作为数据存储。
- **Docker 支持 **: Dockerfile，实现一键容器化部署。
- **并发安全与死锁防范**: 在高并发的转账场景下，严格避免了数据竞争 (Data Race) 与死锁 (Deadlock) 问题。
- **高精度金额处理**: 使用 `shopspring/decimal` 库处理所有金额进出，彻底杜绝浮点数 (float) 带来的精度丢失问题。

## 🧠 核心设计亮点 (Design Decisions)

1. **死锁防范 (Deadlock Prevention)**:
   在执行 A 钱包到 B 钱包的转账操作时，使用了细粒度锁 (`sync.RWMutex`) 锁定单个钱包。为了防止两个钱包互相并发转账时发生死锁，系统在加锁前会**始终按照钱包 ID 的字典序对锁进行排序**，保证加锁顺序的一致性。
2. **无数据竞争 (Data Race Free)**:
   严格控制锁的生命周期。在处理 HTTP GET 请求获取余额信息时，读锁 (`RLock`) 会一直保持到 JSON 序列化结束，确保在读取金额数据的瞬间不会被其他转账协程篡改。
3. **架构分层 (Layered Architecture)**:
   将核心业务逻辑从 HTTP 控制器中抽离，下沉至独立的 `Service` 逻辑层。Gin (REST 控制器) 和 gRPC Handler 退化为纯粹的协议转换层，完美遵循了 DRY (Don't Repeat Yourself) 原则。

## 🛠️ 环境要求

- [Go](https://golang.org/doc/install) 1.25.0 或更高版本 (用于本地运行)
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose (可选，用于容器化运行)

## 🏃‍♂️ 运行指南 (How to Run)

### 方式一：本地直接运行 (原生 Go)
按照题目要求，你可以直接在项目根目录下使用 `go run` 命令启动服务：

```bash
# 启动服务
go run ./cmd/server
```

### 方式二：使用 Docker 容器运行

```bash
docker build -t wallet-service:v1 .
docker run -d --name wallet_app -p 8080:8080 -p 8081:8081 wallet-service:v1
```

## 单元测试

```bash
    go test ./service -v -race -count=
    
    
    PS D:\GO\src\wallet\wallet> go test ./service -v -race -count=1
    === RUN   TestWalletService_ExtremeConcurrency
        wallet_test.go:22: >>> 阶段 1: 并发创建 100 个钱包
        wallet_test.go:36: >>> 阶段 2: 并发执行 5000 次充值与随机读
        wallet_test.go:78: >>> 阶段 3: 并发执行 10000 次随机交叉转账
        wallet_test.go:112: >>> 阶段 4: 盘点系统总资金
        wallet_test.go:124: ✅ 极限并发测试通过！系统初始总资金: 50000，历经 10000 次交叉转账后，总资金: 50000，完美守恒！
    --- PASS: TestWalletService_ExtremeConcurrency (0.04s)

```