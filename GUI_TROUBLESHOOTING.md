# GUI 故障排除指南 / GUI Troubleshooting Guide

## 問題：執行 exe 後沒有 GUI 彈出 / Issue: No GUI Popup After Running exe

### 可能的原因 / Possible Causes

1. **程序在 GUI 顯示前出錯退出 / Program Exits Before GUI Shows**
   - 配置加載失敗
   - 日誌器創建失敗
   - GUI 初始化失敗

2. **窗口被隱藏或最小化 / Window Hidden or Minimized**
   - 窗口可能在屏幕外
   - 可能被其他窗口遮擋

3. **構建配置問題 / Build Configuration Issues**
   - CGO 未啟用
   - 缺少運行時依賴

### 診斷步驟 / Diagnostic Steps

#### 方法 1: 檢查錯誤日誌 / Check Error Logs

1. 檢查日誌文件位置：
   - **Windows**: `%APPDATA%\FileWatcher\logs\`
   - **macOS**: `~/Library/Logs/FileWatcher/`
   - **Linux**: `~/.local/share/file-watcher/logs/`

2. 查看最新的日誌文件，尋找錯誤信息

#### 方法 2: 使用調試版本 / Use Debug Build

構建不帶 `windowsgui` 標誌的版本以查看控制台輸出：

```powershell
# 在 build.ps1 中暫時移除 -H windowsgui 標誌
go build -ldflags="-s -w" -o file-watcher-debug.exe
```

運行調試版本，查看控制台中的錯誤信息。

#### 方法 3: 檢查進程 / Check Process

1. 打開任務管理器（Windows）或活動監視器（macOS/Linux）
2. 檢查 `file-watcher.exe` 是否在運行
3. 如果進程存在但沒有窗口，可能是 GUI 初始化問題

### 常見錯誤和解決方案 / Common Errors and Solutions

#### 錯誤：Failed to load config

**原因**: 配置文件損壞或權限問題

**解決方案**:
1. 刪除配置文件讓程序重新創建：
   - Windows: `%APPDATA%\FileWatcher\config.json`
   - macOS: `~/Library/Application Support/FileWatcher/config.json`
   - Linux: `~/.config/file-watcher/config.json`

2. 確保有讀寫權限

#### 錯誤：Failed to create logger

**原因**: 日誌目錄無法創建或沒有寫入權限

**解決方案**:
1. 檢查日誌目錄權限
2. 確保有足夠的磁盤空間
3. 手動創建日誌目錄

#### 錯誤：Failed to create GUI

**原因**: Fyne GUI 初始化失敗

**解決方案**:
1. 確保 CGO 已啟用（構建時）
2. 檢查系統是否有圖形環境
3. 查看詳細錯誤信息

### 驗證 GUI 是否正常運行 / Verify GUI is Running

1. **檢查任務管理器**:
   - Windows: 打開任務管理器，查找 `file-watcher.exe`
   - 如果進程存在，GUI 可能正在運行但窗口不可見

2. **檢查窗口位置**:
   - 嘗試 Alt+Tab 切換窗口
   - 檢查是否在另一個虛擬桌面（Windows）
   - 檢查是否被最小化到系統托盤

3. **重新啟動應用程序**:
   - 完全退出應用程序
   - 重新運行

### 調試建議 / Debugging Suggestions

1. **啟用詳細日誌**:
   - 檢查日誌文件中的詳細錯誤信息
   - 查看是否有初始化失敗的記錄

2. **測試最小配置**:
   - 使用空的配置文件
   - 確保基本功能可以運行

3. **檢查依賴**:
   - 確保所有 DLL/共享庫都已包含
   - Windows: 檢查 Visual C++ 運行時庫

### 如果問題仍然存在 / If Problem Persists

1. 提供以下信息：
   - 操作系統版本
   - 錯誤日誌內容
   - 任務管理器中是否看到進程
   - 是否有錯誤消息框彈出

2. 嘗試從命令行運行（如果可能）：
   ```powershell
   .\file-watcher.exe
   ```
   查看是否有錯誤輸出

3. 檢查 Windows 事件查看器（Windows）：
   - 查看應用程序錯誤日誌

