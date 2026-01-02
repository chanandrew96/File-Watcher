# 構建說明 (Build Instructions)

## 項目概述

這是一個跨平台的文件監控桌面應用程序，使用 Go 語言開發，支持 Windows、Linux 和 macOS。

## 系統要求

- Go 1.21 或更高版本
- CGO 支持（用於 Fyne GUI）
- 平台特定的構建工具：
  - **Windows**: 無需額外工具
  - **Linux**: 需要安裝開發庫（見下方）
  - **macOS**: 需要 Xcode Command Line Tools

## 依賴安裝

### Linux

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install -y \
    gcc \
    libgl1-mesa-dev \
    xorg-dev \
    libx11-dev \
    libxrandr-dev \
    libxcursor-dev \
    libxi-dev \
    libxinerama-dev \
    libxxf86vm-dev \
    libxext-dev

# Fedora/CentOS/RHEL
sudo dnf install -y \
    gcc \
    mesa-libGL-devel \
    libX11-devel \
    libXrandr-devel \
    libXcursor-devel \
    libXi-devel \
    libXinerama-devel \
    libXxf86vm-devel \
    libXext-devel
```

### macOS

```bash
# 安裝 Xcode Command Line Tools
xcode-select --install
```

### Windows

無需額外安裝，使用標準 Go 工具鏈即可。

## 構建步驟

### 1. 下載依賴

```bash
go mod download
```

### 2. 構建應用程序

#### Windows

```bash
# 構建 Windows 可執行文件
go build -o file-watcher.exe

# 或使用交叉編譯（從其他平台）
GOOS=windows GOARCH=amd64 go build -o file-watcher.exe
```

#### Linux

```bash
# 構建 Linux 可執行文件
go build -o file-watcher

# 或指定架構
GOOS=linux GOARCH=amd64 go build -o file-watcher
```

#### macOS

```bash
# 構建 macOS 可執行文件
go build -o file-watcher

# 或指定架構
GOOS=darwin GOARCH=amd64 go build -o file-watcher
# 對於 Apple Silicon (M1/M2)
GOOS=darwin GOARCH=arm64 go build -o file-watcher
```

### 3. 構建所有平台（交叉編譯）

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o file-watcher-windows-amd64.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o file-watcher-linux-amd64

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o file-watcher-darwin-amd64

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o file-watcher-darwin-arm64
```

## Docker 構建

### 構建 Docker 鏡像

```bash
docker build -t file-watcher:latest .
```

### 注意事項

⚠️ **重要**: 此應用程序設計為桌面 GUI 應用程序。Docker 容器通常不適合運行 GUI 應用程序，因為缺少圖形環境。

Dockerfile 主要用於：
- 構建二進制文件
- 測試非 GUI 組件
- CI/CD 流程

要在容器中運行 GUI，需要：
- X11 轉發（Linux）
- 或修改應用程序以支持無頭模式

## 運行應用程序

### 直接運行

```bash
# Windows
.\file-watcher.exe

# Linux/macOS
./file-watcher
```

### 使用 Go Run

```bash
go run .
```

## 配置文件位置

應用程序會在以下位置創建配置文件：

- **Windows**: `%APPDATA%\FileWatcher\config.json`
- **macOS**: `~/Library/Application Support/FileWatcher/config.json`
- **Linux**: `~/.config/file-watcher/config.json`

## 日誌文件位置

默認日誌目錄：

- **Windows**: `%APPDATA%\FileWatcher\logs\`
- **macOS**: `~/Library/Logs/FileWatcher/`
- **Linux**: `~/.local/share/file-watcher/logs/`

## 故障排除

### 構建錯誤：找不到 C 編譯器

**Linux/macOS**: 安裝開發工具（見上方依賴安裝）

**Windows**: 安裝 MinGW 或使用 TDM-GCC

### 構建錯誤：CGO 相關問題

確保 CGO_ENABLED=1（默認啟用）

```bash
CGO_ENABLED=1 go build
```

### 運行時錯誤：無法顯示 GUI

- 確保有圖形環境（X11/Wayland on Linux, Windows/macOS 桌面）
- 檢查 DISPLAY 環境變量（Linux）
- 確保有足夠的權限訪問顯示服務器

### SMB/NFS 連接問題

- **Windows**: UNC 路徑應以 `\\` 開頭
- **Linux/macOS**: SMB 需要先掛載，NFS 需要已掛載的目錄
- 確保網絡共享可訪問且憑證正確

## 開發模式

### 運行測試

```bash
go test ./...
```

### 代碼格式化

```bash
go fmt ./...
```

### 靜態分析

```bash
go vet ./...
```

## 發布構建

對於發布版本，建議使用以下標誌以減小二進制大小：

```bash
go build -ldflags="-w -s" -o file-watcher
```

- `-w`: 去除 DWARF 調試信息
- `-s`: 去除符號表

## 許可證

MIT License - 詳見 LICENSE 文件

