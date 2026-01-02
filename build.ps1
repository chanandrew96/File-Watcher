# Build script for Windows PowerShell
# Builds the executable to /Publish folder

$ErrorActionPreference = "Stop"

Write-Host "Building File Watcher..." -ForegroundColor Green

# Check if Go is installed
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "Error: Go is not installed or not in PATH" -ForegroundColor Red
    exit 1
}

# Check CGO (required for Fyne)
$cgoEnabled = go env CGO_ENABLED
if ($cgoEnabled -eq "0") {
    Write-Host "Warning: CGO is disabled. Fyne requires CGO enabled." -ForegroundColor Yellow
    Write-Host "Setting CGO_ENABLED=1..." -ForegroundColor Yellow
    $env:CGO_ENABLED = "1"
}

# Check for C compiler (required for CGO)
$hasGCC = Get-Command gcc -ErrorAction SilentlyContinue
$hasClang = Get-Command clang -ErrorAction SilentlyContinue
$hasCC = $false

if ($hasGCC) {
    $gccVersion = & gcc --version 2>&1 | Select-Object -First 1
    Write-Host "Found GCC: $gccVersion" -ForegroundColor Green
    $hasCC = $true
} elseif ($hasClang) {
    $clangVersion = & clang --version 2>&1 | Select-Object -First 1
    Write-Host "Found Clang: $clangVersion" -ForegroundColor Green
    $hasCC = $true
} else {
    Write-Host "ERROR: C compiler (gcc/clang) not found in PATH" -ForegroundColor Red
    Write-Host ""
    Write-Host "Fyne GUI requires a C compiler to build. Please install one of the following:" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Option 1: TDM-GCC (Recommended for Windows)" -ForegroundColor Cyan
    Write-Host "  Download: https://jmeubank.github.io/tdm-gcc/" -ForegroundColor White
    Write-Host "  After installation, add to PATH: C:\TDM-GCC-64\bin" -ForegroundColor Gray
    Write-Host ""
    Write-Host "Option 2: MinGW-w64" -ForegroundColor Cyan
    Write-Host "  Download: https://www.mingw-w64.org/downloads/" -ForegroundColor White
    Write-Host "  Or use installer: https://sourceforge.net/projects/mingw-w64/" -ForegroundColor White
    Write-Host ""
    Write-Host "Option 3: MSYS2 (Includes MinGW-w64)" -ForegroundColor Cyan
    Write-Host "  Download: https://www.msys2.org/" -ForegroundColor White
    Write-Host "  After installation, run: pacman -S mingw-w64-x86_64-gcc" -ForegroundColor Gray
    Write-Host ""
    Write-Host "After installing, restart your terminal and run this script again." -ForegroundColor Yellow
    Write-Host ""
    exit 1
}

# Create Publish directory if it doesn't exist
$publishDir = Join-Path $PSScriptRoot "Publish"
if (-not (Test-Path $publishDir)) {
    New-Item -ItemType Directory -Path $publishDir | Out-Null
    Write-Host "Created Publish directory" -ForegroundColor Yellow
}

# Download dependencies
Write-Host "Downloading dependencies..." -ForegroundColor Cyan
go mod download
if ($LASTEXITCODE -ne 0) {
    Write-Host "Failed to download dependencies" -ForegroundColor Red
    exit 1
}

# Verify Fyne dependency
Write-Host "Verifying Fyne dependency..." -ForegroundColor Cyan
$fyneVersion = go list -m fyne.io/fyne/v2 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "  Fyne version: $fyneVersion" -ForegroundColor Green
} else {
    Write-Host "  Warning: Could not verify Fyne version" -ForegroundColor Yellow
}

# Build Windows executable
Write-Host "Building Windows executable..." -ForegroundColor Cyan
$outputPath = Join-Path $publishDir "file-watcher.exe"

# Try building with CGO
try {
    $env:CGO_ENABLED = "1"
    go build -ldflags="-w -s" -o $outputPath 2>&1 | ForEach-Object {
        if ($_ -match "error|Error|ERROR") {
            Write-Host $_ -ForegroundColor Red
        } else {
            Write-Host $_
        }
    }
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "Build successful! Output: $outputPath" -ForegroundColor Green
        
        # Display file size
        if (Test-Path $outputPath) {
            $fileInfo = Get-Item $outputPath
            $sizeMB = [math]::Round($fileInfo.Length / 1MB, 2)
            Write-Host "File size: $sizeMB MB" -ForegroundColor Cyan
            
            # Ask if user wants to run the executable
            $run = Read-Host "Do you want to run the executable? (Y/N)"
            if ($run -eq "Y" -or $run -eq "y") {
                Write-Host "Running application..." -ForegroundColor Cyan
                & $outputPath
            }
        }
    } else {
        Write-Host ""
        Write-Host "========================================" -ForegroundColor Red
        Write-Host "Build failed!" -ForegroundColor Red
        Write-Host "========================================" -ForegroundColor Red
        Write-Host ""
        
        # Check specific error types
        $buildOutput = go build -ldflags="-w -s" -o $outputPath 2>&1 | Out-String
        
        if ($buildOutput -match "cgo.*gcc.*not found") {
            Write-Host "Error: C compiler (gcc) not found" -ForegroundColor Red
            Write-Host ""
            Write-Host "Solution: Install a C compiler:" -ForegroundColor Yellow
            Write-Host "  1. TDM-GCC: https://jmeubank.github.io/tdm-gcc/" -ForegroundColor Cyan
            Write-Host "  2. Add compiler bin directory to PATH" -ForegroundColor Cyan
            Write-Host "  3. Restart terminal and try again" -ForegroundColor Cyan
        } elseif ($buildOutput -match "runtime/cgo") {
            Write-Host "Error: CGO runtime error" -ForegroundColor Red
            Write-Host ""
            Write-Host "Possible causes:" -ForegroundColor Yellow
            Write-Host "  1. C compiler not properly installed or not in PATH" -ForegroundColor Cyan
            Write-Host "  2. CGO_ENABLED is disabled (should be 1)" -ForegroundColor Cyan
            Write-Host "  3. Missing system libraries" -ForegroundColor Cyan
        } else {
            Write-Host "Build error details:" -ForegroundColor Yellow
            Write-Host $buildOutput -ForegroundColor Gray
        }
        
        Write-Host ""
        Write-Host "For more help, see BUILD.md" -ForegroundColor Gray
        exit 1
    }
} catch {
    Write-Host "Build error: $_" -ForegroundColor Red
    exit 1
}
