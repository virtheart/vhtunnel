.PHONY: build build-server build-client build-console client console run-client run-console deploy-server swag

build: build-server build-client build-console

server: build-server

client: build-client

console: build-console

swag:
	@echo "Generating Swagger docs..."
	@swag init -g cmd/console/main.go -o console/docs

run-client: client
	@echo "Running client..."
	@./bin/client

run-console: console
	@echo "Running console..."
	@./bin/console

build-server:
	@echo "Building server..."
	@go build -o bin/server ./cmd/server

build-client:
	@echo "Building client..."
	@go build -o bin/client ./cmd/client

build-console: swag
	@echo "Building console..."
	@go build -o bin/console ./cmd/console

deploy-server:
	@echo "Deploying server..."
	@./scripts/deploy_server.sh
