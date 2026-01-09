# GitHub Actions 故障排除指南 / Troubleshooting Guide

## HTTP 403 錯誤：Resource not accessible by integration

### 問題描述
上傳 Release assets 時出現 HTTP 403 錯誤，錯誤信息：
```
✗ Failed to upload file (HTTP 403)
Response: {"message":"Resource not accessible by integration",...}
```

### 解決方案

#### 方法 1: 檢查倉庫 Workflow 權限設置（推薦）

1. 前往 GitHub 倉庫頁面
2. 點擊 **Settings** > **Actions** > **General**
3. 滾動到 **Workflow permissions** 部分
4. 選擇 **Read and write permissions**
5. 點擊 **Save**

這會允許所有工作流讀取和寫入倉庫內容，包括上傳 Release assets。

#### 方法 2: 確認工作流中的權限設置

工作流文件已經包含了權限設置：
```yaml
permissions:
  contents: write
```

如果仍然出現 403 錯誤，請確認：
- 倉庫設置允許工作流寫入權限
- 沒有其他權限限制覆蓋了工作流設置

#### 方法 3: 檢查 Release 是否已發布

確保 Release 狀態是 **Published**，而不是 **Draft**。只有已發布的 Release 才能上傳 assets。

### 驗證步驟

1. **檢查倉庫設置**:
   - Settings > Actions > General
   - Workflow permissions: Read and write permissions

2. **檢查工作流權限**:
   - 確認每個 job 都有 `permissions: contents: write`

3. **檢查 Release 狀態**:
   - 確保 Release 是 Published 狀態

4. **重新運行工作流**:
   - 如果修改了設置，需要創建新的 Release 或重新運行工作流

### 其他常見錯誤

#### HTTP 404: Release not found
- 確保 Release ID 正確
- 確保 Release 已創建

#### HTTP 422: Validation failed
- 檢查檔案大小（GitHub 限制為 2GB）
- 檢查檔案名稱格式
- 確保 Content-Type 正確

#### 構建失敗
- 檢查 CGO 是否啟用（Fyne 需要）
- 檢查系統依賴是否安裝（Linux）
- 檢查 Go 版本是否正確

### 需要幫助？

如果問題仍然存在，請：
1. 檢查 Actions 日誌獲取詳細錯誤信息
2. 確認倉庫設置正確
3. 查看 [GitHub Actions 文檔](https://docs.github.com/en/actions)

