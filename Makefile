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

# Windows 专用编译（隐藏控制台窗口）
# 在 Windows 环境下执行: make build-client-win
build-client-win:
	@echo "Building client for Windows (GUI mode)..."
	@go build -ldflags "-H=windowsgui" -o bin/vhtunnel.exe ./cmd/client

build-console: swag
	@echo "Building console..."
	@go build -o bin/console ./cmd/console

deploy-server:
	@echo "Deploying server..."
	@./scripts/deploy_server.sh
