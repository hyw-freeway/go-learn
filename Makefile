# Windows 用户：建议安装 make（scoop install make 或 choco install make）
# 也可以直接复制命令运行

.PHONY: help tidy run build test fmt lint deps-up deps-down deps-logs

help:
	@echo "可用命令："
	@echo "  make tidy        整理依赖（≈ npm install）"
	@echo "  make run         本地运行服务"
	@echo "  make build       编译为单二进制 bin/server"
	@echo "  make test        运行单元测试"
	@echo "  make fmt         格式化代码"
	@echo "  make deps-up     启动 MySQL + Redis（docker compose）"
	@echo "  make deps-down   停止 MySQL + Redis"
	@echo "  make deps-logs   查看依赖容器日志"

tidy:
	go mod tidy

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test -v ./...

fmt:
	go fmt ./...

deps-up:
	cd deploy && docker compose up -d

deps-down:
	cd deploy && docker compose down

deps-logs:
	cd deploy && docker compose logs -f
