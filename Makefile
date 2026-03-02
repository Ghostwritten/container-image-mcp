.PHONY: build test lint clean

BINARY_NAME := container-image-mcp
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

build:
	go build -o bin/$(BINARY_NAME) ./cmd/container-image-mcp

test:
	go test ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/

# Multi-platform build
build-all: clean
	for p in $(PLATFORMS); do \
		GOOS=$${p%/*} GOARCH=$${p#*/} go build -o bin/$(BINARY_NAME)-$${p%/*}-$${p#*/} ./cmd/container-image-mcp; \
	done
