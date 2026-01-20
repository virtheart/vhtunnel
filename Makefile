.PHONY: build build-server build-client build-console client console run-client run-console

build: build-server build-client build-console

server: build-server

client: build-client

console: build-console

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

build-console:
	@echo "Building console..."
	@go build -o bin/console ./cmd/console
