# Build script for TurdSweeper on Windows
# Creates an installer-ready package

$ErrorActionPreference = "Stop"

$AppName = "TurdSweeper"
$AppId = "com.turdsweeper.app"
$Version = "1.0.0"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir
Set-Location $ProjectRoot

Write-Host "=== TurdSweeper Windows Build Script ===" -ForegroundColor Cyan
Write-Host ""

# Clean previous build
Write-Host "Cleaning previous build..."
if (Test-Path "build\windows") { Remove-Item -Recurse -Force "build\windows" }
if (Test-Path "$AppName.exe") { Remove-Item -Force "$AppName.exe" }
New-Item -ItemType Directory -Force -Path "build\windows" | Out-Null

# Build
Write-Host "Building for windows/amd64..."
$env:CGO_ENABLED = "1"
$env:GOOS = "windows"
$env:GOARCH = "amd64"

go build -ldflags="-H windowsgui" -o "build\windows\$AppName.exe" .\cmd\turdsweeper

if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed!" -ForegroundColor Red
    exit 1
}

# Copy icon
Copy-Item "Icon.png" "build\windows\$AppName.png"

# Check if fyne is available for packaging
$fyneAvailable = Get-Command fyne -ErrorAction SilentlyContinue

if ($fyneAvailable) {
    Write-Host "Packaging with fyne..."
    fyne package --target windows --executable "build\windows\$AppName.exe" --icon Icon.png --name $AppName --app-id $AppId

    if ($LASTEXITCODE -eq 0) {
        Write-Host ""
        Write-Host "=== Build Complete ===" -ForegroundColor Green
        Write-Host "Executable: $ProjectRoot\$AppName.exe"
    }
} else {
    Write-Host ""
    Write-Host "=== Build Complete ===" -ForegroundColor Green
    Write-Host "Executable: $ProjectRoot\build\windows\$AppName.exe"
    Write-Host ""
    Write-Host "Note: Install fyne CLI to create a proper Windows package:" -ForegroundColor Yellow
    Write-Host "  go install fyne.io/fyne/v2/cmd/fyne@latest"
    Write-Host "  fyne package --target windows --icon Icon.png"
}

Write-Host ""
Write-Host "To run: .\build\windows\$AppName.exe"
