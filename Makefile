.PHONY: build build-server build-client build-console upload

build: build-server build-client build-console

build-server:
	@echo "Building server..."
	@go build -o bin/server ./cmd/server

build-client:
	@echo "Building client..."
	@go build -o bin/client ./cmd/client

build-console:
	@echo "Building console..."
	@go build -o bin/console ./cmd/console

upload:
	@echo "Uploading server to remote..."
	@scp bin/server root@101.126.33.173:/root/vhtunnel/
	@scp config/server.yaml root@101.126.33.173:/root/vhtunnel/
	@ssh root@101.126.33.173 "chmod +x /root/vhtunnel/server"