.PHONY: all build build-cli build-daemon build-desktop test lint clean proto install

# Build all binaries
all: build

# Build all binaries
build: build-cli build-daemon build-desktop

# Build CLI binary
build-cli:
	@echo "Building jetpack CLI..."
	@mkdir -p bin
	@go build -o bin/jetpack ./cmd/jetpack

# Build daemon binary (Linux only)
build-daemon:
	@echo "Building jetpackd daemon..."
	@mkdir -p bin
	@GOOS=linux go build -o bin/jetpackd ./cmd/jetpackd

# Build desktop app
build-desktop:
	@echo "Building jetpack-desktop..."
	@mkdir -p bin
	@cd cmd/jetpack-desktop && wails build
	@echo "Desktop app built in cmd/jetpack-desktop/build/"

# Run tests
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...

# Run linter
lint:
	@echo "Running linters..."
	@golangci-lint run

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/ dist/ coverage.out
	@rm -rf cmd/jetpack-desktop/build/

# Generate protobuf code
proto:
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		internal/api/proto/*.proto

# Install binaries to $GOPATH/bin
install: build-cli
	@echo "Installing jetpack to $(GOPATH)/bin..."
	@cp bin/jetpack $(GOPATH)/bin/

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Run CLI in dev mode
run-cli:
	@go run ./cmd/jetpack $(ARGS)

# Run daemon in dev mode (Linux only)
run-daemon:
	@sudo go run ./cmd/jetpackd

.DEFAULT_GOAL := build

