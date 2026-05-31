@echo off
REM ================================================
REM BNS Data Query System - Linux Binary Build Script
REM This script compiles the Go project into a 64-bit Linux binary
REM ================================================

:: Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: Go compiler not found. Please ensure Go is installed and added to PATH.
    pause
    exit /b 1
)

:: Set compilation environment variables for Linux
setlocal
set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0

:: Build the project
echo [1/3] Preparing build environment...
echo [2/3] Compiling Linux binary...
go build -o bnszs-data -ldflags="-s -w" main.go

:: Check if build succeeded
if %ERRORLEVEL% EQU 0 (
    echo [3/3] Build successful! Output file: bnszs-data
    echo.
    echo Build Information:
    echo - Platform: Linux amd64
    echo - Output File: %CD%\bnszs-data
    echo - Build Time: %DATE% %TIME%
) else (
    echo Error: Build failed. Please check error messages.
    pause
    endlocal
    exit /b 1
)

:: Restore environment variables
endlocal

:: Usage instructions
echo.
echo Usage:
 echo 1. Upload the binary to your Linux server
 echo 2. Make it executable: chmod +x bnszs-data
 echo 3. Run the program: ./bnszs-data [data directory path]

echo Build completed.
pause