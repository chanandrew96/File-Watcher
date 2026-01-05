# File Watcher / 文件監控器

一個高性能、低資源消耗的跨平台桌面應用程序，用於監控多個目錄的文件變化，支持本地路徑和網絡共享（SMB/NFS）。

A high-performance, low-resource cross-platform desktop application for monitoring file changes in multiple directories, supporting local paths and network shares (SMB/NFS).

---

## 功能特性 / Features

- ✅ **跨平台支持 / Cross-platform Support**: Windows、Linux、macOS
- ✅ **多目錄監控 / Multi-directory Monitoring**: 同時監控多個目錄路徑
- ✅ **網絡共享支持 / Network Share Support**: 
  - SMB/UNC 路徑（Windows: `\\Server\Share`）
  - NFS 掛載點
- ✅ **文件事件監控 / File Event Monitoring**: 
  - 文件創建 / File Creation
  - 文件修改 / File Modification
  - 文件刪除 / File Deletion
  - 文件重命名 / File Rename
  - 權限變更 / Permission Changes
- ✅ **靈活的日誌格式 / Flexible Log Formats**: 
  - JSON 格式
  - 純文本格式（.log）
- ✅ **圖形用戶界面 / Graphical User Interface**: 使用 Fyne 構建的現代 GUI
- ✅ **安全憑證存儲 / Secure Credential Storage**: 使用系統 keyring 安全存儲 SMB/NFS 憑證
- ✅ **實時日誌查看 / Real-time Log Viewing**: 可滾動的日誌查看器，自動刷新
- ✅ **運行時配置 / Runtime Configuration**: 無需重啟即可更新監控目錄和日誌設置
- ✅ **低資源消耗 / Low Resource Usage**: 高效的文件系統監控，適合低配置硬件

## 系統要求 / System Requirements

- Go 1.21 或更高版本 / Go 1.21 or higher
- **C 編譯器 / C Compiler** (Fyne GUI 需要 / Required for Fyne GUI):
  - **Windows**: TDM-GCC, MinGW-w64, 或 MSYS2
  - **Linux**: `gcc` (通常已安裝)
  - **macOS**: Xcode Command Line Tools
- 操作系統 / Operating System: Windows 10+, Linux (主流發行版), macOS 10.13+

**注意 / Note**: 如果構建失敗並提示缺少 C 編譯器，請參見 [INSTALL_C_COMPILER.md](INSTALL_C_COMPILER.md) 獲取安裝指南。

## 快速開始 / Quick Start

### 安裝 / Installation

#### 從源代碼構建 / Build from Source

**選項 1: 使用 GitHub Actions（推薦，無需本地 C 編譯器） / Option 1: Use GitHub Actions (Recommended, No Local C Compiler Needed)**

1. 在 GitHub 上創建一個新的 Release
2. GitHub Actions 會自動構建所有平台的可執行文件
3. 構建完成後，從 Release 頁面下載

**選項 2: 本地構建 / Option 2: Local Build**

1. **克隆倉庫 / Clone Repository**:
```bash
git clone <repository-url>
cd File-Watcher
```

2. **下載依賴 / Download Dependencies**:
```bash
go mod download
```

3. **構建應用程序 / Build Application**:

**使用構建腳本（需要本地 C 編譯器） / Using Build Script (Requires Local C Compiler)**:

```powershell
# Windows PowerShell
.\build.ps1
```

```bash
# Linux/macOS
chmod +x build.sh
./build.sh
```

構建的可執行文件將輸出到 `Publish` 文件夾。

**手動構建 / Manual Build**:

```bash
# Windows
go build -o Publish/file-watcher.exe

# Linux
go build -o Publish/file-watcher

# macOS
go build -o Publish/file-watcher
```

詳細構建說明請參見 [BUILD.md](BUILD.md)

### 運行 / Running

```bash
# Windows
.\Publish\file-watcher.exe

# Linux/macOS
./Publish/file-watcher
```

首次運行時，應用程序會創建默認配置文件。

## 使用說明 / Usage

### 添加監控目錄 / Adding Monitored Directories

1. 點擊 **"Add Directory"** 按鈕
2. 輸入目錄路徑：
   - **本地路徑 / Local Path**: `/home/user/documents` (Linux/macOS) 或 `C:\Users\User\Documents` (Windows)
   - **SMB 路徑**: `\\ServerName\ShareName\Path` (Windows) 或已掛載的 SMB 路徑 (Linux/macOS)
   - **NFS 路徑**: `/mnt/nfs/share` (需要先掛載)
3. 如果是網絡共享，輸入用戶名和密碼
4. 選擇網絡類型（SMB 或 NFS）
5. 點擊 **"Save"**

### 配置日誌 / Configuring Logs

- **日誌格式 / Log Format**: 從下拉菜單選擇 "json" 或 "text"
- **日誌目錄 / Log Directory**: 輸入或瀏覽選擇日誌保存目錄，點擊 **"Apply"** 應用更改

### 查看日誌 / Viewing Logs

- 日誌查看器自動顯示最後 100 行日誌
- 點擊 **"Refresh Logs"** 手動刷新
- 當前日誌文件路徑顯示在設置區域

### 編輯/刪除目錄 / Editing/Removing Directories

- 選擇表格中的目錄
- 點擊 **"Edit Directory"** 或 **"Remove Directory"** 進行操作

## 配置文件 / Configuration

配置文件自動保存在平台特定位置：

- **Windows**: `%APPDATA%\FileWatcher\config.json`
- **macOS**: `~/Library/Application Support/FileWatcher/config.json`
- **Linux**: `~/.config/file-watcher/config.json`

配置文件示例：

```json
{
  "directories": [
    {
      "path": "C:\\Users\\User\\Documents",
      "is_smb": false,
      "is_nfs": false
    },
    {
      "path": "\\\\Server\\Share\\Folder",
      "username": "user",
      "is_smb": true,
      "is_nfs": false
    }
  ],
  "log_dir": "C:\\Users\\User\\AppData\\Roaming\\FileWatcher\\logs",
  "log_format": "text"
}
```

**注意 / Note**: 密碼不會存儲在配置文件中，而是使用系統 keyring 安全存儲。

## 日誌格式 / Log Formats

### 文本格式 / Text Format

```
[2024-01-15 10:30:45.123] CREATE | C:\Users\User\Documents | file.txt | Size: 1024 | Dir: false | Mode: -rw-r--r--
[2024-01-15 10:30:46.456] MODIFY | C:\Users\User\Documents | file.txt | Size: 2048 | Dir: false | Mode: -rw-r--r--
```

### JSON 格式

```json
{"timestamp":"2024-01-15T10:30:45.123Z","path":"C:\\Users\\User\\Documents","file":"file.txt","event":"CREATE","size":1024,"is_dir":false,"mode":"-rw-r--r--"}
{"timestamp":"2024-01-15T10:30:46.456Z","path":"C:\\Users\\User\\Documents","file":"file.txt","event":"MODIFY","size":2048,"is_dir":false,"mode":"-rw-r--r--"}
```

## 網絡共享注意事項 / Network Share Notes

### Windows SMB

- UNC 路徑格式：`\\ServerName\ShareName\Path`
- 可以直接監控 UNC 路徑（無需掛載）
- 需要提供有效的用戶名和密碼

### Linux/macOS SMB

- SMB 共享需要先使用 `mount` 或 `mount_smbfs` 掛載
- 監控已掛載的目錄路徑
- 憑證在掛載時提供

### NFS

- NFS 共享需要先掛載
- 監控已掛載的目錄路徑
- 確保 NFS 服務器可訪問

## 故障排除 / Troubleshooting

### 無法監控目錄 / Cannot Monitor Directory

- 檢查目錄路徑是否正確
- 確保有讀取權限
- 對於網絡共享，確保網絡連接正常且憑證正確

### GUI 無法顯示 / GUI Not Displaying

- **Linux**: 確保 DISPLAY 環境變量設置正確
- 檢查是否有圖形環境（X11/Wayland）
- 確保有足夠的權限訪問顯示服務器

### 日誌文件未創建 / Log Files Not Created

- 檢查日誌目錄權限
- 確保有寫入權限
- 檢查磁盤空間

### 憑證存儲問題 / Credential Storage Issues

- 某些系統可能需要額外的 keyring 服務
- Linux: 確保 `libsecret` 或 `gnome-keyring` 可用
- macOS: 使用系統 Keychain
- Windows: 使用 Windows Credential Manager

## 開發 / Development

### 項目結構 / Project Structure

```
.
├── main.go          # 主程序入口 / Main entry point
├── config.go        # 配置管理 / Configuration management
├── watcher.go       # 文件監控核心 / File monitoring core
├── logger.go        # 日誌記錄 / Logging
├── gui.go           # GUI 界面 / GUI interface
├── go.mod           # Go 模塊定義 / Go module definition
├── Dockerfile       # Docker 構建文件 / Docker build file
├── build.ps1        # Windows 構建腳本 / Windows build script
├── build.sh         # Linux/macOS 構建腳本 / Linux/macOS build script
├── build-all.ps1    # 全平台構建腳本 / All-platform build script
├── BUILD.md         # 構建說明 / Build instructions
├── EXECUTION.md     # 執行說明 / Execution guide
└── README.md        # 本文件 / This file
```

### 構建腳本 / Build Scripts

- **build.ps1**: Windows PowerShell 構建腳本，構建當前平台的可執行文件到 `Publish` 文件夾
- **build.sh**: Linux/macOS Bash 構建腳本，構建當前平台的可執行文件到 `Publish` 文件夾
- **build-all.ps1**: 構建所有平台的可執行文件（Windows、Linux、macOS，多種架構）

### 貢獻 / Contributing

歡迎提交問題和拉取請求！

Issues and pull requests are welcome!

## 許可證 / License

MIT License - 詳見 [LICENSE](LICENSE) 文件

## 作者 / Author

Andrew Chan

## 版本歷史 / Version History

- **v1.0.0**: 初始版本
  - 基本文件監控功能
  - GUI 界面
  - SMB/NFS 支持
  - 多種日誌格式
