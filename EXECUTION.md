# 執行說明 (Execution Guide)

## 應用程序執行方式

### 1. 直接執行

#### Windows

```powershell
# 使用構建的可執行文件
.\file-watcher.exe

# 或使用 Go run
go run .
```

#### Linux

```bash
# 使用構建的可執行文件
./file-watcher

# 或使用 Go run
go run .
```

#### macOS

```bash
# 使用構建的可執行文件
./file-watcher

# 或使用 Go run
go run .
```

### 2. 後台運行（Linux/macOS）

```bash
# 使用 nohup
nohup ./file-watcher > /dev/null 2>&1 &

# 或使用 systemd (Linux)
# 創建服務文件 /etc/systemd/system/file-watcher.service
```

### 3. 系統服務（Linux - systemd 示例）

創建服務文件 `/etc/systemd/system/file-watcher.service`:

```ini
[Unit]
Description=File Watcher - Directory Monitoring Application
After=network.target

[Service]
Type=simple
User=your-username
WorkingDirectory=/path/to/file-watcher
ExecStart=/path/to/file-watcher/file-watcher
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

啟用和啟動服務：

```bash
sudo systemctl daemon-reload
sudo systemctl enable file-watcher
sudo systemctl start file-watcher
```

**注意**: 由於這是 GUI 應用程序，作為系統服務運行可能需要 X11 轉發或無頭模式修改。

## 首次運行

1. **啟動應用程序**: 執行可執行文件
2. **自動配置**: 應用程序會自動創建配置文件（如果不存在）
3. **添加目錄**: 使用 GUI 添加要監控的目錄
4. **配置日誌**: 設置日誌格式和目錄
5. **開始監控**: 應用程序會立即開始監控已添加的目錄

## 運行時功能

### 添加監控目錄

1. 點擊 **"Add Directory"**
2. 輸入目錄路徑
3. 如果是網絡共享，提供憑證
4. 保存

**注意**: 新添加的目錄會立即開始監控，無需重啟。

### 更新日誌設置

1. **更改日誌格式**: 從下拉菜單選擇新格式，立即生效
2. **更改日誌目錄**: 
   - 輸入新路徑或點擊 "Browse..." 選擇
   - 點擊 **"Apply"** 應用更改
   - 新的日誌文件會在指定目錄創建

### 查看實時日誌

- 日誌查看器每 5 秒自動刷新
- 點擊 **"Refresh Logs"** 手動刷新
- 顯示最後 100 行日誌

### 編輯/刪除目錄

- 選擇表格中的目錄行
- 點擊 **"Edit Directory"** 或 **"Remove Directory"**
- 更改會立即生效

## 停止應用程序

### 正常停止

- 關閉 GUI 窗口
- 或使用 Ctrl+C（命令行模式）

### 強制停止

```bash
# Linux/macOS
pkill -f file-watcher

# 或查找進程 ID
ps aux | grep file-watcher
kill <PID>
```

```powershell
# Windows PowerShell
Get-Process file-watcher | Stop-Process
```

## 配置文件位置

應用程序會在以下位置創建和讀取配置文件：

- **Windows**: `%APPDATA%\FileWatcher\config.json`
- **macOS**: `~/Library/Application Support/FileWatcher/config.json`
- **Linux**: `~/.config/file-watcher/config.json`

## 日誌文件位置

默認日誌目錄：

- **Windows**: `%APPDATA%\FileWatcher\logs\`
- **macOS**: `~/Library/Logs/FileWatcher/`
- **Linux**: `~/.local/share/file-watcher/logs/`

日誌文件命名格式：
- **文本格式**: `file-watcher-YYYY-MM-DD.log`
- **JSON 格式**: `file-watcher-YYYY-MM-DD.json`

每天自動創建新的日誌文件。

## 環境變量

應用程序支持以下環境變量（可選）：

- `CONFIG_DIR`: 覆蓋配置文件目錄
- `LOG_DIR`: 覆蓋默認日誌目錄

## 命令行參數

當前版本不支持命令行參數，所有配置通過 GUI 或配置文件進行。

## 性能考慮

### 監控大量目錄

- 應用程序設計為高效監控多個目錄
- 每個目錄在獨立的 goroutine 中監控
- 事件通過緩衝通道處理，避免阻塞

### 低資源硬件

- 使用 fsnotify（基於操作系統原生事件）
- 最小化 CPU 和內存使用
- 日誌寫入使用緩衝和批量處理

### 網絡共享監控

- SMB/NFS 路徑需要網絡連接
- 網絡中斷會導致監控暫停
- 應用程序會定期檢查網絡訪問狀態

## 故障排除

### 應用程序無法啟動

1. **檢查依賴**: 確保所有 Go 模塊已下載
   ```bash
   go mod download
   ```

2. **檢查權限**: 確保有執行權限
   ```bash
   chmod +x file-watcher
   ```

3. **檢查 GUI 環境**: 
   - Linux: 確保 DISPLAY 變量設置
   - 確保有圖形環境運行

### 無法監控目錄

1. **檢查路徑**: 確保路徑正確且存在
2. **檢查權限**: 確保有讀取權限
3. **網絡共享**: 確保網絡連接正常，憑證正確

### 日誌未生成

1. **檢查日誌目錄權限**: 確保有寫入權限
2. **檢查磁盤空間**: 確保有足夠空間
3. **檢查配置**: 驗證日誌目錄設置正確

### GUI 無響應

1. **檢查系統資源**: 確保有足夠的內存和 CPU
2. **重啟應用程序**: 關閉並重新啟動
3. **檢查日誌**: 查看應用程序日誌文件

## 最佳實踐

1. **定期備份配置**: 備份配置文件以備恢復
2. **監控日誌大小**: 定期清理舊日誌文件
3. **網絡共享**: 確保網絡穩定，考慮使用 VPN
4. **權限管理**: 使用最小必要權限運行應用程序
5. **資源監控**: 監控系統資源使用情況

## 安全注意事項

1. **憑證存儲**: 密碼存儲在系統 keyring 中，相對安全
2. **配置文件**: 配置文件不包含密碼，但仍應保護
3. **日誌文件**: 日誌可能包含敏感信息，保護日誌文件
4. **網絡共享**: 使用加密連接（SMB3, NFSv4 with encryption）

## 支持

如遇問題，請：
1. 檢查日誌文件
2. 查看 README.md 和 BUILD.md
3. 提交問題報告（包含錯誤信息和系統信息）

