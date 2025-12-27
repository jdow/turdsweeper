#!/bin/bash
set -e

# Build script for TurdSweeper macOS universal binary
# Creates a .app bundle that runs on both Intel and Apple Silicon Macs

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
BUILD_DIR="$PROJECT_ROOT/build"
APP_NAME="TurdSweeper"
APP_ID="com.turdsweeper.app"

cd "$PROJECT_ROOT"

echo "=== TurdSweeper macOS Build Script ==="
echo ""

# Clean previous build
echo "Cleaning previous build..."
rm -rf "$BUILD_DIR"
rm -rf "$APP_NAME.app"
mkdir -p "$BUILD_DIR"

# Build for arm64 (Apple Silicon)
echo "Building for arm64 (Apple Silicon)..."
GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 go build -o "$BUILD_DIR/$APP_NAME-arm64" ./cmd/turdsweeper

# Build for amd64 (Intel)
echo "Building for amd64 (Intel)..."
GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 go build -o "$BUILD_DIR/$APP_NAME-amd64" ./cmd/turdsweeper

# Create universal binary
echo "Creating universal binary..."
lipo -create -output "$BUILD_DIR/$APP_NAME-universal" \
    "$BUILD_DIR/$APP_NAME-arm64" \
    "$BUILD_DIR/$APP_NAME-amd64"

# Verify universal binary
echo "Verifying universal binary..."
file "$BUILD_DIR/$APP_NAME-universal"

# Package as .app bundle
echo "Packaging as macOS app bundle..."
fyne package \
    --target darwin \
    --executable "$BUILD_DIR/$APP_NAME-universal" \
    --name "$APP_NAME" \
    --app-id "$APP_ID" \
    --icon Icon.png

echo ""
echo "=== Build Complete ==="
echo "App bundle: $PROJECT_ROOT/$APP_NAME.app"
echo ""
echo "To run: open $APP_NAME.app"
echo "To create DMG: ./scripts/create-dmg.sh"
