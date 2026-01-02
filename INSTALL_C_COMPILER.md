# C 編譯器安裝指南 / C Compiler Installation Guide

## 為什麼需要 C 編譯器？ / Why Do We Need a C Compiler?

Fyne GUI 框架需要 CGO（C Go）支持，這要求系統安裝 C 編譯器（gcc 或 clang）。

Fyne GUI framework requires CGO (C Go) support, which requires a C compiler (gcc or clang) to be installed on your system.

---

## Windows 安裝選項 / Windows Installation Options

### 選項 1: TDM-GCC（推薦 / Recommended）

**最簡單的安裝方式 / Easiest Installation**

1. **下載 / Download**: https://jmeubank.github.io/tdm-gcc/
2. **安裝 / Install**: 運行安裝程序，選擇默認選項
3. **添加到 PATH / Add to PATH**:
   - 默認安裝路徑: `C:\TDM-GCC-64\bin`
   - 安裝程序通常會自動添加到 PATH
   - 如果沒有，手動添加到系統環境變量 PATH

4. **驗證 / Verify**:
   ```powershell
   gcc --version
   ```

### 選項 2: MinGW-w64

1. **下載 / Download**: 
   - 官方網站: https://www.mingw-w64.org/downloads/
   - 或使用安裝程序: https://sourceforge.net/projects/mingw-w64/

2. **安裝 / Install**:
   - 解壓到 `C:\mingw64` 或類似路徑
   - 將 `C:\mingw64\bin` 添加到 PATH

3. **驗證 / Verify**:
   ```powershell
   gcc --version
   ```

### 選項 3: MSYS2（包含 MinGW-w64）

1. **下載 / Download**: https://www.msys2.org/

2. **安裝 / Install**:
   ```bash
   # 在 MSYS2 終端中運行
   pacman -Syu
   pacman -S mingw-w64-x86_64-gcc
   ```

3. **添加到 PATH**:
   - 將 `C:\msys64\mingw64\bin` 添加到 PATH

4. **驗證 / Verify**:
   ```powershell
   gcc --version
   ```

---

## 安裝後步驟 / After Installation

1. **重啟終端 / Restart Terminal**: 
   - 關閉所有 PowerShell/CMD 窗口
   - 重新打開終端

2. **驗證安裝 / Verify Installation**:
   ```powershell
   gcc --version
   go env CGO_ENABLED
   ```

3. **運行構建腳本 / Run Build Script**:
   ```powershell
   .\build.ps1
   ```

---

## 故障排除 / Troubleshooting

### 問題: `gcc: command not found`

**解決方案 / Solution**:
- 確保 gcc 已添加到 PATH
- 重啟終端
- 檢查 PATH: `$env:PATH -split ';' | Select-String 'gcc'`

### 問題: `CGO_ENABLED=0`

**解決方案 / Solution**:
```powershell
$env:CGO_ENABLED = "1"
go env -w CGO_ENABLED=1
```

### 問題: 構建仍然失敗

**解決方案 / Solution**:
1. 確認 gcc 在 PATH 中: `where.exe gcc`
2. 確認 CGO 已啟用: `go env CGO_ENABLED`
3. 檢查 Go 版本: `go version` (需要 1.21+)
4. 清理並重新構建:
   ```powershell
   go clean -cache
   go mod download
   .\build.ps1
   ```

---

## 快速檢查清單 / Quick Checklist

- [ ] C 編譯器已安裝
- [ ] 編譯器已添加到 PATH
- [ ] 終端已重啟
- [ ] `gcc --version` 可以運行
- [ ] `go env CGO_ENABLED` 顯示 `1`
- [ ] 構建腳本可以運行

---

## 需要幫助？ / Need Help?

如果遇到問題，請：
1. 檢查 [BUILD.md](BUILD.md) 獲取詳細構建說明
2. 查看 [README.md](README.md) 了解項目信息
3. 提交 Issue 並附上錯誤信息

