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
	@if exist cmd\client\icon.ico del cmd\client\icon.ico
	@if exist cmd\client\rsrc_windows.syso del cmd\client\rsrc_windows.syso
	@powershell -Command "Add-Type -AssemblyName System.Drawing; \$$img = [System.Drawing.Image]::FromFile('cmd/client/icon.png'); \$$bmp = New-Object System.Drawing.Bitmap(\$$img, 32, 32); \$$icon = [System.Drawing.Icon]::FromHandle(\$$bmp.GetHicon()); \$$fs = New-Object System.IO.FileStream('cmd/client/icon.ico', 'Create'); \$$icon.Save(\$$fs); \$$fs.Close(); \$$icon.Dispose(); \$$bmp.Dispose(); \$$img.Dispose()"
	@rsrc -ico cmd/client/icon.ico -o cmd/client/rsrc_windows.syso
	@set CGO_ENABLED=1 && \
	set GOOS=windows && \
	set GOARCH=amd64 && \
	go build -ldflags "-s -w -H=windowsgui -extldflags '-static'" -o bin/vhtunnel.exe ./cmd/client || \
	(echo "Build failed. Ensure TDM-GCC is installed and 'gcc' is in PATH." && exit 1)

build-console: swag
	@echo "Building console..."
	@go build -o bin/console ./cmd/console

deploy-server:
	@echo "Deploying server..."
	@./scripts/deploy_server.sh
