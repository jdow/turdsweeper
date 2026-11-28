# TurdSweeper

A Minesweeper clone built with Go and [Fyne](https://fyne.io/) - but instead of mines, you're avoiding turds!

This is a hobby project I built to learn how to create GUI applications using the Fyne toolkit. It's fully functional and cross-platform. AI assistance (Claude) was used to speed up development, write tests, and create build scripts.

**Note:** Pre-built binaries are not currently available as I don't have a way to sign releases for distribution. You'll need to build from source.

## How to Play

The goal is to reveal all cells that don't contain turds without clicking on any turds.

### Controls

- **Left-click**: Reveal a cell
- **Right-click / alt-tap**: Cycle through markers (Flag → Maybe → Clear)

### Rules

1. **Numbers** indicate how many turds are in the 8 adjacent cells
2. **Empty cells** (no adjacent turds) automatically reveal their neighbors
3. **Flags** mark cells you think contain turds
4. **Maybe markers** (?) are for cells you're unsure about
5. **Win** by revealing all non-turd cells
6. **Lose** by clicking on a turd

### Game Modes

- **Easy**: 9×9 grid with 10 turds
- **Medium**: 16×16 grid with 40 turds
- **Hard**: 30×16 grid with 99 turds
- **Custom**: Choose your own dimensions (5–100) and turd count (1 to cells − 1); invalid values show a message instead of starting a game

### Tips

- Your first click is always safe - if you click on a turd, it gets relocated
- Use flags to mark known turds and track your progress
- The counter shows: flags placed / total turds
- The timer starts when you make your first click

## Building from Source

### Prerequisites

- **All platforms**: Go 1.24 or later
- **All platforms**: Fyne CLI: `go install fyne.io/tools/cmd/fyne@latest`
- **macOS**: Xcode Command Line Tools: `xcode-select --install`
- **macOS** (optional): `brew install create-dmg` for prettier DMG files
- **Linux**: GCC and graphics libraries (see below)
- **Windows**: GCC via MinGW-w64 or TDM-GCC

#### Linux Dependencies (Debian/Ubuntu)

```bash
sudo apt-get install gcc libgl1-mesa-dev xorg-dev
```

#### Linux Dependencies (Fedora)

```bash
sudo dnf install gcc mesa-libGL-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libXxf86vm-devel
```

### Quick Start

```bash
# Clone the repository
git clone https://github.com/jdow/turdsweeper.git
cd turdsweeper

# Build and run
make run
```

### Make Targets

Run `make help` to see all available targets:

| Target | Description |
|--------|-------------|
| `make` | Build for current platform |
| `make run` | Build and run |
| `make test` | Run tests |
| `make test-race` | Run tests with race detector |
| `make lint` | Run golangci-lint |
| `make clean` | Remove build artifacts |
| `make macos` | Build macOS universal app bundle |
| `make dmg` | Build macOS DMG (includes app bundle) |
| `make linux` | Build Linux tarball with install script |
| `make windows` | Build Windows executable |

### macOS

Creates a universal app bundle that runs on both Intel and Apple Silicon Macs:

```bash
# Build the app bundle
make macos

# Run it
open TurdSweeper.app

# Create a DMG for distribution
make dmg
```

For a prettier DMG with proper icon layout, install `create-dmg` first:
```bash
brew install create-dmg
make dmg
```

### Linux

```bash
# Build and create tarball
make linux

# Extract and install
tar -xzf turdsweeper-1.0.0-linux-amd64.tar.gz
./install.sh

# Run
turdsweeper
```

The install script places files in `~/.local/` and creates a desktop entry for your application menu.

To uninstall:
```bash
./uninstall.sh
```

### Windows

```powershell
# Build
make windows

# Run
.\build\windows\TurdSweeper.exe
```

Or using the scripts directly:
```powershell
.\scripts\build-windows.ps1
```

## Project Structure

```
turdsweeper/
├── cmd/turdsweeper/     # Application entry point
├── internal/
│   ├── board/           # Game board UI component
│   ├── cell/            # Individual cell widget
│   ├── game/            # Game orchestration and logic
│   ├── mode/            # Difficulty mode selector
│   ├── resources/       # Embedded images and icons
│   └── theme/           # Custom Fyne theme
├── scripts/             # Build scripts
├── Makefile             # Build automation
├── FyneApp.toml         # Fyne app configuration
├── Icon.png             # Application icon
├── LICENSE              # MIT License
└── README.md            # This file
```

## Development

### Running Tests

```bash
make test
```

### Running with Race Detector

```bash
make test-race
```

### Linting

```bash
# Requires: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
make lint
```

### Cross-Compiling

Fyne apps require CGO, so cross-compiling requires a C cross-compiler. For most users, it's easier to build on each target platform directly. In particular, `make linux` on macOS needs a Linux cross C compiler (for example, install Zig and set `CC`) and will fail early with a hint if none is found.

## License

MIT License - see [LICENSE](LICENSE) for details.

## Credits

Built with [Fyne](https://fyne.io/) - a cross-platform GUI toolkit for Go.
