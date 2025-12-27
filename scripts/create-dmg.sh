#!/bin/bash
set -e

# Creates a DMG file for distribution with Applications symlink
# Uses create-dmg tool if available for a nicer result, otherwise falls back to hdiutil

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
APP_NAME="TurdSweeper"
DMG_NAME="$APP_NAME.dmg"
DMG_TEMP="$PROJECT_ROOT/build/dmg-temp"
VOLUME_NAME="$APP_NAME"

cd "$PROJECT_ROOT"

if [ ! -d "$APP_NAME.app" ]; then
    echo "Error: $APP_NAME.app not found. Run build-macos.sh first."
    exit 1
fi

echo "Creating DMG..."

# Clean up
rm -rf "$DMG_TEMP"
rm -f "$DMG_NAME"

# Check if create-dmg is available (brew install create-dmg)
if command -v create-dmg &> /dev/null; then
    echo "Using create-dmg for styled DMG..."

    create-dmg \
        --volname "$VOLUME_NAME" \
        --window-pos 200 120 \
        --window-size 600 400 \
        --icon-size 100 \
        --icon "$APP_NAME.app" 150 185 \
        --app-drop-link 450 185 \
        --hide-extension "$APP_NAME.app" \
        "$DMG_NAME" \
        "$APP_NAME.app"
else
    echo "Using hdiutil (install create-dmg for a prettier result: brew install create-dmg)..."

    # Create temporary directory with app and Applications symlink
    mkdir -p "$DMG_TEMP"
    cp -R "$APP_NAME.app" "$DMG_TEMP/"
    ln -s /Applications "$DMG_TEMP/Applications"

    # Create DMG
    hdiutil create \
        -volname "$VOLUME_NAME" \
        -srcfolder "$DMG_TEMP" \
        -ov \
        -format UDZO \
        "$DMG_NAME"

    # Clean up temp directory
    rm -rf "$DMG_TEMP"
fi

echo ""
echo "=== DMG Created ==="
echo "File: $PROJECT_ROOT/$DMG_NAME"
echo "Size: $(du -h "$DMG_NAME" | cut -f1)"
echo ""
echo "Users can drag $APP_NAME.app to Applications folder to install."
