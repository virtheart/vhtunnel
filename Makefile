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

# 标准客户端编译
build-client:
	@echo "Building client..."
	@go build -o bin/vhtunnel ./cmd/client

# Windows 专用编译（静态链接 + 隐藏控制台）
# 适用于在 Windows 本地编译（使用 PowerShell/CMD）
# 注意：
# 1. 必须安装 TDM-GCC (推荐) 或 MinGW-w64，并确保 gcc 在 PATH 中
# 2. 如果你在 Linux 上交叉编译，请手动设置 CC=x86_64-w64-mingw32-gcc
build-client-win:
	@echo "Building client for Windows (Static linked GUI mode)..."
	@powershell -ExecutionPolicy Bypass -File cmd/client/generate_icon.ps1
	@rsrc -ico cmd/client/icon.ico -o cmd/client/rsrc_windows.syso
	@CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui -extldflags '-static'" -o bin/vhtunnel.exe ./cmd/client || \
	(echo "Build failed. Ensure TDM-GCC is installed and 'gcc' is in PATH." && exit 1)

build-console: swag
	@echo "Building console..."
	@go build -o bin/console ./cmd/console

deploy-server:
	@echo "Deploying server..."
	@./scripts/deploy_server.sh
