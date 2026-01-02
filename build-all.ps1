# Build script for all platforms (Windows PowerShell)
# Builds executables for Windows, Linux, and macOS to /Publish folder

$ErrorActionPreference = "Stop"

Write-Host "Building File Watcher for all platforms..." -ForegroundColor Green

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

# Build configurations
$builds = @(
    @{OS="windows"; ARCH="amd64"; EXT=".exe"; NAME="file-watcher-windows-amd64.exe"},
    @{OS="windows"; ARCH="arm64"; EXT=".exe"; NAME="file-watcher-windows-arm64.exe"},
    @{OS="linux"; ARCH="amd64"; EXT=""; NAME="file-watcher-linux-amd64"},
    @{OS="linux"; ARCH="arm64"; EXT=""; NAME="file-watcher-linux-arm64"},
    @{OS="darwin"; ARCH="amd64"; EXT=""; NAME="file-watcher-darwin-amd64"},
    @{OS="darwin"; ARCH="arm64"; EXT=""; NAME="file-watcher-darwin-arm64"}
)

$successCount = 0
$failCount = 0

foreach ($build in $builds) {
    $outputPath = Join-Path $publishDir $build.NAME
    Write-Host "Building $($build.OS)/$($build.ARCH)..." -ForegroundColor Cyan
    
    $env:GOOS = $build.OS
    $env:GOARCH = $build.ARCH
    go build -ldflags="-w -s" -o $outputPath
    
    if ($LASTEXITCODE -eq 0) {
        $successCount++
        $fileInfo = Get-Item $outputPath -ErrorAction SilentlyContinue
        if ($fileInfo) {
            $sizeMB = [math]::Round($fileInfo.Length / 1MB, 2)
            Write-Host "  ✓ Success: $($build.NAME) ($sizeMB MB)" -ForegroundColor Green
        } else {
            Write-Host "  ✓ Success: $($build.NAME)" -ForegroundColor Green
        }
    } else {
        $failCount++
        Write-Host "  ✗ Failed: $($build.NAME)" -ForegroundColor Red
    }
}

# Reset environment
Remove-Item Env:\GOOS -ErrorAction SilentlyContinue
Remove-Item Env:\GOARCH -ErrorAction SilentlyContinue

Write-Host "`nBuild Summary:" -ForegroundColor Yellow
Write-Host "  Successful: $successCount" -ForegroundColor Green
Write-Host "  Failed: $failCount" -ForegroundColor $(if ($failCount -eq 0) { "Green" } else { "Red" })
Write-Host "`nOutput directory: $publishDir" -ForegroundColor Cyan

