.PHONY: all build run test test-race lint clean macos dmg linux windows help

# Default target
all: build

# Build for current platform
build:
	go build -o turdsweeper ./cmd/turdsweeper

# Build and run
run:
	go run ./cmd/turdsweeper

# Run tests
test:
	go test ./...

# Run tests with race detector
test-race:
	go test -race ./...

# Run linter (requires golangci-lint: https://golangci-lint.run/usage/install/)
lint:
	golangci-lint run ./...

# Clean build artifacts
clean:
	rm -rf build/
	rm -rf TurdSweeper.app
	rm -f TurdSweeper.dmg
	rm -f turdsweeper
	rm -f turdsweeper.exe
	rm -f turdsweeper-*.tar.gz

# macOS universal binary app bundle
macos:
	./scripts/build-macos.sh

# macOS DMG (builds the app bundle first)
dmg: macos
	./scripts/create-dmg.sh

# Linux tarball with install script
linux:
	./scripts/build-linux.sh

# Windows executable
windows:
	powershell -ExecutionPolicy Bypass -File ./scripts/build-windows.ps1

# Show help
help:
	@echo "TurdSweeper Build Targets:"
	@echo ""
	@echo "  make          - Build for current platform"
	@echo "  make run      - Build and run"
	@echo "  make test     - Run tests"
	@echo "  make test-race - Run tests with race detector"
	@echo "  make lint     - Run golangci-lint"
	@echo "  make clean    - Remove build artifacts"
	@echo ""
	@echo "Platform-specific builds:"
	@echo "  make macos    - Build macOS universal app bundle"
	@echo "  make dmg      - Build macOS DMG (includes macos target)"
	@echo "  make linux    - Build Linux tarball with install script"
	@echo "  make windows  - Build Windows executable"
