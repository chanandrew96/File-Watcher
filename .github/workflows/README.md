# GitHub Actions 工作流說明 / GitHub Actions Workflows

## Release 自動構建 / Automatic Release Builds

當您在 GitHub 上發布一個新的 Release 時，GitHub Actions 會自動：

When you publish a new Release on GitHub, GitHub Actions will automatically:

1. **構建所有平台 / Build All Platforms**:
   - Windows (amd64) - `.exe` 和 `.zip`
   - Linux (amd64) - 可執行文件和 `.tar.gz`
   - macOS (Intel 和 Apple Silicon) - 可執行文件和 `.tar.gz`

2. **上傳到 Release / Upload to Release**:
   - 所有構建的文件會自動上傳到 Release 頁面
   - 包括壓縮包和單獨的可執行文件

## 使用方法 / How to Use

### 創建 Release / Create Release

1. 在 GitHub 倉庫頁面，點擊 **"Releases"**
2. 點擊 **"Draft a new release"** 或 **"Create a new release"**
3. 填寫：
   - **Tag version**: 例如 `v1.0.0`
   - **Release title**: 例如 `Version 1.0.0`
   - **Description**: 發布說明
4. 點擊 **"Publish release"**

### 自動構建 / Automatic Build

- GitHub Actions 會自動觸發
- 構建過程約需 5-10 分鐘
- 構建完成後，文件會出現在 Release 頁面的 **"Assets"** 部分

### 下載構建 / Download Builds

從 Release 頁面下載對應平台的文件：

- **Windows**: `file-watcher-windows-amd64-v1.0.0.zip` 或 `file-watcher.exe`
- **Linux**: `file-watcher-linux-amd64-v1.0.0.tar.gz` 或 `file-watcher-linux-amd64`
- **macOS Intel**: `file-watcher-darwin-amd64-v1.0.0.tar.gz`
- **macOS Apple Silicon**: `file-watcher-darwin-arm64-v1.0.0.tar.gz`
- **macOS Universal**: `file-watcher-darwin-universal-v1.0.0.tar.gz` (包含兩個架構)

## 優勢 / Advantages

✅ **無需本地 C 編譯器 / No Local C Compiler Needed**
- 構建在 GitHub 的服務器上進行
- 不需要在本地安裝 gcc 或其他編譯工具

✅ **自動化 / Automated**
- 一次發布，自動構建所有平台
- 無需手動構建和上傳

✅ **一致性 / Consistency**
- 所有構建使用相同的環境
- 確保構建結果的一致性

## 查看構建狀態 / Check Build Status

1. 在 GitHub 倉庫頁面，點擊 **"Actions"** 標籤
2. 選擇 **"Build and Release"** 工作流
3. 查看構建日誌和狀態

## 故障排除 / Troubleshooting

### 構建失敗 / Build Failed

1. 檢查 Actions 頁面的構建日誌
2. 確認 Go 版本兼容（需要 1.21+）
3. 確認所有依賴都已正確下載

### 文件未上傳 / Files Not Uploaded

1. 檢查 Release 是否已發布（不是草稿）
2. 確認 GitHub Token 權限正確
3. 查看 Actions 日誌中的上傳步驟

## 手動觸發 / Manual Trigger

如果需要手動觸發構建（不創建 Release），可以：

1. 修改工作流文件，添加 `workflow_dispatch` 觸發器
2. 在 Actions 頁面手動運行工作流

