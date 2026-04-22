# AI For Learn · Backend

> 一个用于"前端转后端"系统教学的 Go 后端项目，配套教学文档见 `docs/`。

## 技术栈

| 层 | 选型 | 用途 |
|---|---|---|
| 语言 | Go 1.22 | 主语言 |
| Web 框架 | Gin | HTTP 路由 / 中间件 |
| 配置 | Viper | 配置管理 |
| ORM | GORM（后续接入） | MySQL 操作 |
| Redis | go-redis（后续接入） | 缓存 / 分布式锁 |
| 数据库 | MySQL 8 | 主库 |
| 缓存 | Redis 7 | 缓存 |

## 目录结构

```
backend/
├── cmd/server/         程序入口（main 函数）
├── internal/           业务代码（外部不可 import）
│   ├── config/         配置加载
│   ├── handler/        HTTP 处理层（≈ controller）
│   ├── service/        业务逻辑层
│   ├── repository/     数据访问层
│   ├── model/          数据模型
│   ├── middleware/     中间件
│   └── router/         路由注册
├── pkg/                可被外部复用的公共代码
├── configs/            配置文件
├── deploy/             部署相关（docker-compose.yml）
├── docs/               教学文档
├── scripts/            脚本
├── go.mod / go.sum     依赖管理
└── Makefile            常用命令
```

## 快速开始

### 1. 安装 Go

```powershell
# 用 winget 一键安装
winget install --id GoLang.Go -e

# 或者从官网下载：https://go.dev/dl/
# 安装后重开终端，验证：
go version
```

### 2. 启动依赖（MySQL + Redis）

```powershell
# 确保 Docker Desktop 已启动
cd deploy
docker compose up -d

# 验证
docker ps
```

### 3. 安装项目依赖

```powershell
# 在项目根目录执行
go mod tidy
```

### 4. 启动服务

```powershell
go run ./cmd/server
```

### 5. 验证

```powershell
# 浏览器访问，或用 Postman/curl
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/ping
```

## 教学进度

- [x] 第 1 讲：后台开发世界观
- [ ] 第 2 讲：项目骨架与 Go 速成
- [ ] 第 3 讲：HTTP / TCP 深入
- [ ] ...
