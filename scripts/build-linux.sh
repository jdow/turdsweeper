#!/bin/bash
set -e

# Build script for TurdSweeper on Linux
# Creates a tarball with the binary and desktop integration files

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
BUILD_DIR="$PROJECT_ROOT/build"
APP_NAME="turdsweeper"
APP_DISPLAY_NAME="TurdSweeper"
APP_ID="com.turdsweeper.app"
VERSION="$(sed -n 's/^Version = "\(.*\)"/\1/p' "$PROJECT_ROOT/FyneApp.toml")"

cd "$PROJECT_ROOT"

echo "=== TurdSweeper Linux Build Script ==="
echo ""

# CGO needs a target-platform C compiler. Cross-compiling from macOS requires
# one to be installed explicitly; fail early with an actionable message.
if [ "$(uname -s)" = "Darwin" ] && [ -z "${CC:-}" ] \
    && ! command -v x86_64-linux-gnu-gcc > /dev/null \
    && ! command -v zig > /dev/null; then
    echo "Error: cross-compiling a CGO app from macOS needs a Linux C cross-compiler." >&2
    echo "Install one (for example 'brew install zig' and set CC), or run this script on Linux." >&2
    exit 1
fi

# Clean previous build
echo "Cleaning previous build..."
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/linux"

# Detect architecture
ARCH=$(uname -m)
case $ARCH in
    x86_64)
        GOARCH="amd64"
        ;;
    aarch64|arm64)
        GOARCH="arm64"
        ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

echo "Building for linux/$GOARCH..."
CGO_ENABLED=1 GOOS=linux GOARCH=$GOARCH go build -o "$BUILD_DIR/linux/$APP_NAME" ./cmd/turdsweeper

# Create desktop entry
echo "Creating desktop entry..."
cat > "$BUILD_DIR/linux/$APP_NAME.desktop" << EOF
[Desktop Entry]
Type=Application
Name=$APP_DISPLAY_NAME
Comment=A Minesweeper clone - avoid the turds!
Exec=$APP_NAME
Icon=$APP_NAME
Terminal=false
Categories=Game;LogicGame;
Keywords=minesweeper;puzzle;game;
EOF

# Copy icon
cp "$PROJECT_ROOT/Icon.png" "$BUILD_DIR/linux/$APP_NAME.png"

# Create install script
cat > "$BUILD_DIR/linux/install.sh" << 'EOF'
#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_DIR="${HOME}/.local"

echo "Installing TurdSweeper..."

# Create directories
mkdir -p "$INSTALL_DIR/bin"
mkdir -p "$INSTALL_DIR/share/applications"
mkdir -p "$INSTALL_DIR/share/icons/hicolor/80x80/apps"

# Install binary
cp "$SCRIPT_DIR/turdsweeper" "$INSTALL_DIR/bin/"
chmod +x "$INSTALL_DIR/bin/turdsweeper"

# Install desktop entry
cp "$SCRIPT_DIR/turdsweeper.desktop" "$INSTALL_DIR/share/applications/"

# Install icon
cp "$SCRIPT_DIR/turdsweeper.png" "$INSTALL_DIR/share/icons/hicolor/80x80/apps/"

# Update desktop database
if command -v update-desktop-database &> /dev/null; then
    update-desktop-database "$INSTALL_DIR/share/applications" 2>/dev/null || true
fi

echo ""
echo "=== Installation Complete ==="
echo "Binary installed to: $INSTALL_DIR/bin/turdsweeper"
echo ""
echo "Make sure $INSTALL_DIR/bin is in your PATH."
echo "You can run the game by typing: turdsweeper"
echo "Or find it in your application menu."
EOF
chmod +x "$BUILD_DIR/linux/install.sh"

# Create uninstall script
cat > "$BUILD_DIR/linux/uninstall.sh" << 'EOF'
#!/bin/bash
set -e

INSTALL_DIR="${HOME}/.local"

echo "Uninstalling TurdSweeper..."

rm -f "$INSTALL_DIR/bin/turdsweeper"
rm -f "$INSTALL_DIR/share/applications/turdsweeper.desktop"
rm -f "$INSTALL_DIR/share/icons/hicolor/80x80/apps/turdsweeper.png"

if command -v update-desktop-database &> /dev/null; then
    update-desktop-database "$INSTALL_DIR/share/applications" 2>/dev/null || true
fi

echo "TurdSweeper has been uninstalled."
EOF
chmod +x "$BUILD_DIR/linux/uninstall.sh"

# Create tarball
echo "Creating tarball..."
TARBALL="$APP_NAME-$VERSION-linux-$GOARCH.tar.gz"
cd "$BUILD_DIR"
tar -czvf "$TARBALL" -C linux .
mv "$TARBALL" "$PROJECT_ROOT/"

echo ""
echo "=== Build Complete ==="
echo "Tarball: $PROJECT_ROOT/$TARBALL"
echo ""
echo "To install:"
echo "  tar -xzf $TARBALL"
echo "  ./install.sh"
