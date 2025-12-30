.PHONY: build clean test install release all

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION) -s -w"
BINARY := ce
BUILD_DIR := bin

all: build

build:
	@echo "Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./cmd/ce

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

test:
	@echo "Running tests..."
	go test -v ./...

install: build
	@echo "Installing to ~/.local/bin..."
	@mkdir -p ~/.local/bin
	@cp $(BUILD_DIR)/$(BINARY) ~/.local/bin/
	@echo "Installed! Make sure ~/.local/bin is in your PATH"

# Cross-compile for releases
release:
	@echo "Building release binaries..."
	@mkdir -p $(BUILD_DIR)
	
	@echo "  → Linux amd64"
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 ./cmd/ce
	
	@echo "  → Linux arm64"
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-arm64 ./cmd/ce
	
	@echo "  → macOS amd64"
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-amd64 ./cmd/ce
	
	@echo "  → macOS arm64 (Apple Silicon)"
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-arm64 ./cmd/ce
	
	@echo "  → Windows amd64"
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe ./cmd/ce

	@echo "  → Windows arm64"
	GOOS=windows GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-arm64.exe ./cmd/ce

	@echo "Done! Binaries in $(BUILD_DIR)/"
	@ls -lh $(BUILD_DIR)/

# Development helpers
dev: build
	@$(BUILD_DIR)/$(BINARY) --help

run:
	go run ./cmd/ce $(ARGS)

fmt:
	go fmt ./...

lint:
	golangci-lint run

deps:
	go mod download
	go mod tidy

# Generate embedded files (if using go generate)
generate:
	go generate ./...
