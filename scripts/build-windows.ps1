# Build script for TurdSweeper on Windows
# Creates an installer-ready package

$ErrorActionPreference = "Stop"

$AppName = "TurdSweeper"
$AppId = "com.turdsweeper.app"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir
Set-Location $ProjectRoot

Write-Host "=== TurdSweeper Windows Build Script ===" -ForegroundColor Cyan
Write-Host ""

Write-Host "Cleaning previous build..."
if (Test-Path "build\windows") { Remove-Item -Recurse -Force "build\windows" }
if (Test-Path "$AppName.exe") { Remove-Item -Force "$AppName.exe" }
New-Item -ItemType Directory -Force -Path "build\windows" | Out-Null

# Remember the caller's environment so we do not leak GOOS/GOARCH/CGO_ENABLED.
$originalEnv = @{
    CGO_ENABLED = $env:CGO_ENABLED
    GOOS        = $env:GOOS
    GOARCH      = $env:GOARCH
}

try {
    Write-Host "Building for windows/amd64..."
    $env:CGO_ENABLED = "1"
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"

    go build -ldflags="-H windowsgui" -o "build\windows\$AppName.exe" .\cmd\turdsweeper
    if ($LASTEXITCODE -ne 0) {
        throw "Build failed!"
    }

    Copy-Item "Icon.png" "build\windows\$AppName.png"

    $fyneAvailable = Get-Command fyne -ErrorAction SilentlyContinue
    if ($fyneAvailable) {
        Write-Host "Packaging with fyne..."
        fyne package --target windows --executable "build\windows\$AppName.exe" --icon Icon.png --name $AppName --app-id $AppId

        if ($LASTEXITCODE -ne 0) {
            throw "Packaging failed!"
        }

        Write-Host ""
        Write-Host "=== Build Complete ===" -ForegroundColor Green
        Write-Host "Executable: $ProjectRoot\$AppName.exe"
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
} finally {
    foreach ($key in $originalEnv.Keys) {
        $value = $originalEnv[$key]
        if ($null -eq $value) {
            Remove-Item "Env:$key" -ErrorAction SilentlyContinue
        } else {
            Set-Item "Env:$key" $value
        }
    }
}
