.PHONY: build build-server build-client build-console client console run-client run-console deploy-server swag

build: build-server build-client build-console

server: build-server

client: build-client

console: build-console

swag:
	@echo "Generating Swagger docs..."
	@swag init -g cmd/console/main.go -o console/docs

run-client:
	@echo "Running client..."
	@./bin/vhtunnel

run-console: console
	@echo "Running console..."
	@./bin/console

build-server:
	@echo "Building server..."
	@go build -o bin/server ./cmd/server

# 标准客户端编译（适用于当前系统）
build-client:
	@echo "Building client..."
	@go build -o bin/vhtunnel ./cmd/client

# Windows 专用编译（静态链接 + 隐藏控制台）
# 适用于在 Linux 上交叉编译 Windows 版本，或者在 Windows 上使用 MinGW 编译
# 注意：这需要安装 mingw-w64 (Linux) 或 TDM-GCC/MinGW (Windows)
build-client-win:
	@echo "Building client for Windows (Static linked GUI mode)..."
	@CGO_ENABLED=1 \
	CC=x86_64-w64-mingw32-gcc \
	CXX=x86_64-w64-mingw32-g++ \
	GOOS=windows \
	GOARCH=amd64 \
	go build -ldflags "-s -w -H=windowsgui -extldflags '-static'" -o bin/vhtunnel.exe ./cmd/client

build-console: swag
	@echo "Building console..."
	@go build -o bin/console ./cmd/console

deploy-server:
	@echo "Deploying server..."
	@./scripts/deploy_server.sh
