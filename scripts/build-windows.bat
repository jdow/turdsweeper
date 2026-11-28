@echo off
setlocal enabledelayedexpansion

:: Build script for TurdSweeper on Windows
:: Builds the executable; use build-windows.ps1 for fyne packaging.

set APP_NAME=TurdSweeper
set APP_ID=com.turdsweeper.app

:: Get script directory
set SCRIPT_DIR=%~dp0
set PROJECT_ROOT=%SCRIPT_DIR%..
cd /d "%PROJECT_ROOT%"

echo === TurdSweeper Windows Build Script ===
echo.

:: Clean previous build
echo Cleaning previous build...
if exist build\windows rmdir /s /q build\windows
if exist "%APP_NAME%.exe" del "%APP_NAME%.exe"
mkdir build\windows

:: Build
echo Building for windows/amd64...
set CGO_ENABLED=1
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-H windowsgui" -o "build\windows\%APP_NAME%.exe" .\cmd\turdsweeper

if %ERRORLEVEL% neq 0 (
    echo Build failed!
    exit /b 1
)

:: Copy icon
copy Icon.png "build\windows\%APP_NAME%.png"

echo.
echo === Build Complete ===
echo Executable: %PROJECT_ROOT%\build\windows\%APP_NAME%.exe
echo.
echo To create a proper Windows installer, use fyne package:
echo   fyne package --target windows --icon Icon.png
echo.
echo Or use the executable directly from build\windows\
