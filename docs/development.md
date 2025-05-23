# Wolf 專案代碼規範

## 命名規範

### 包名
- 使用小寫字母
- 使用單數形式
- 避免使用下劃線
- 避免使用縮寫
- 例如：`user`, `order`, `payment`

### 變量名
- 使用小寫駝峰命名法
- 使用有意義的名稱
- 避免使用縮寫
- 例如：`userID`, `orderNumber`, `paymentAmount`

### 函數名
- 使用駝峰命名法
- 使用動詞開頭
- 使用有意義的名稱
- 例如：`GetUser`, `CreateOrder`, `ProcessPayment`

### 結構體名
- 使用駝峰命名法
- 使用名詞
- 使用有意義的名稱
- 例如：`User`, `Order`, `Payment`

### 接口名
- 使用駝峰命名法
- 使用名詞
- 通常以 `er` 結尾
- 例如：`Reader`, `Writer`, `Handler`

## 註釋規範

### 包註釋
- 每個包都應該有包註釋
- 說明包的功能和用途
- 例如：
```go
// Package user provides user management functionality.
package user
```

### 函數註釋
- 每個導出函數都應該有註釋
- 說明函數的功能、參數和返回值
- 例如：
```go
// GetUser retrieves a user by ID.
// Returns nil if user not found.
func GetUser(id string) (*User, error)
```

### 結構體註釋
- 每個導出結構體都應該有註釋
- 說明結構體的用途和字段含義
- 例如：
```go
// User represents a user in the system.
type User struct {
    ID        string    // 用戶ID
    Name      string    // 用戶名稱
    CreatedAt time.Time // 創建時間
}
```

## 錯誤處理

### 錯誤定義
- 使用自定義錯誤類型
- 錯誤信息應該清晰明確
- 例如：
```go
type Error struct {
    Code    int
    Message string
}
```

### 錯誤處理
- 使用 `if err != nil` 檢查錯誤
- 錯誤應該被記錄
- 錯誤應該被返回
- 例如：
```go
if err != nil {
    logger.Error("failed to get user", zap.Error(err))
    return nil, err
}
```

## 日誌規範

### 日誌級別
- DEBUG: 調試信息
- INFO: 一般信息
- WARN: 警告信息
- ERROR: 錯誤信息
- FATAL: 致命錯誤

### 日誌格式
- 使用結構化日誌
- 包含時間戳
- 包含日誌級別
- 包含錯誤信息
- 例如：
```go
logger.Info("user created",
    zap.String("user_id", user.ID),
    zap.String("name", user.Name),
)
```

## 測試規範

### 單元測試
- 每個導出函數都應該有單元測試
- 測試文件命名為 `*_test.go`
- 測試函數命名為 `Test*`
- 例如：
```go
func TestGetUser(t *testing.T) {
    // 測試代碼
}
```

### 集成測試
- 每個服務都應該有集成測試
- 測試文件放在 `test` 目錄下
- 測試函數命名為 `Test*`
- 例如：
```go
func TestUserService(t *testing.T) {
    // 測試代碼
}
```

## 代碼組織

### 目錄結構
```
.
├── cmd/                    # 主程序入口
│   └── server/            # 服務器入口
├── internal/              # 內部包
│   ├── api/              # API 相關
│   ├── cache/            # 緩存相關
│   ├── config/           # 配置管理
│   ├── db/               # 數據庫相關
│   ├── di/               # 依賴注入
│   ├── errors/           # 錯誤處理
│   ├── handler/          # HTTP處理器
│   ├── log/              # 日誌處理
│   ├── middleware/       # 中間件
│   ├── model/            # 數據模型
│   ├── repository/       # 數據訪問層
│   ├── server/           # 服務器相關
│   ├── service/          # 業務邏輯層
│   └── util/             # 工具函數
├── api/                  # API 定義
├── config/              # 配置文件
├── docker/              # Docker 相關
├── docs/                # 文檔
├── logs/                # 日誌文件
├── .env.example        # 環境變量示例
├── .gitignore         # Git忽略文件
├── Dockerfile         # Docker構建文件
├── docker-compose.yml # Docker編排文件
├── go.mod             # Go模塊文件
├── go.sum             # Go依賴校驗
├── Makefile           # 構建腳本
└── README.md          # 項目說明
```

### 文件組織
- 相關的代碼放在一起
- 每個文件不超過500行
- 每個函數不超過50行
- 每個結構體不超過20個字段

## 依賴管理

### 版本控制
- 使用 `go.mod` 管理依賴
- 指定具體版本號
- 定期更新依賴
- 例如：
```go
require (
    github.com/gin-gonic/gin v1.9.1
    gorm.io/gorm v1.25.4
)
```

### 更新策略
- 定期檢查依賴更新
- 測試更新後的依賴
- 記錄更新日誌
- 例如：
```go
// 更新依賴
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
```

## 代碼審查

### 審查重點
- 代碼是否符合規範
- 是否有安全隱患
- 是否有性能問題
- 是否有測試覆蓋
- 是否有文檔說明

### 審查流程
1. 提交代碼
2. 自動化檢查
3. 人工審查
4. 修改問題
5. 合併代碼

## 最佳實踐

### 代碼質量
- 使用 linter 檢查代碼
- 使用 formatter 格式化代碼
- 使用 vet 檢查代碼
- 例如：
```bash
go vet ./...
gofmt -w .
golint ./...
```

### 性能優化
- 使用 pprof 分析性能
- 使用 benchmark 測試性能
- 使用 trace 分析性能
- 例如：
```bash
go test -bench=. -benchmem
go tool pprof http://localhost:6060/debug/pprof/heap
```

### 安全檢查
- 使用 gosec 檢查安全問題
- 使用 dependency-check 檢查依賴
- 使用 sonarqube 檢查代碼
- 例如：
```bash
gosec ./...
dependency-check --scan .
sonar-scanner
```

## 代碼風格

### 1. 命名規範
- **包名**：全部小寫，避免下劃線與複數（如 internal/log、internal/db）。
- **檔案名**：全部小寫，單詞間用下劃線分隔（如 user_service.go）。
- **變數/函數/方法**：駝峰式命名（如 userID, getUserByID）。
- **結構體/介面**：首字母大寫（如 UserService, Logger）。
- **常數**：全部大寫，單詞間用下劃線（如 MAX_RETRY_COUNT）。

### 2. 註釋規範
- **包註釋**：每個 package 頂部需有簡要說明。
- **函數/方法註釋**：公開函數必須有註釋，描述功能、參數、返回值、錯誤情境。
- **結構體欄位註釋**：重要欄位需加註釋。
- **多語言註釋**：建議中英文並存，便於國際協作。

### 3. 目錄與結構
- **分層清晰**：internal/（核心邏輯）、cmd/（入口）、api/（proto）、docker/（容器）、config/（配置）、docs/（文檔）。
- **每層只做單一職責**，避免跨層調用。
- **避免循環依賴**。

### 4. 錯誤處理
- **錯誤必須處理**，不可忽略（如 if err != nil ...）。
- **自定義錯誤型別**，用 internal/errors 包統一管理。
- **錯誤訊息需明確，便於排查**。
- **不要用 panic，除非不可恢復的致命錯誤**。

### 5. 日誌規範
- **統一用 internal/log.Logger**，禁止 fmt.Println/Print。
- **log 格式必須為 JSON，並帶有 traceId**。
- **敏感資訊不得寫入日誌**。
- **log 級別分明（Debug/Info/Warn/Error/Fatal）**。

### 6. 測試規範
- **單元測試必須覆蓋核心邏輯**，檔名以 _test.go 結尾。
- **測試用例需覆蓋正常、異常、邊界情境**。
- **可用 testify/assert 進行斷言**。
- **CI/CD pipeline 必須自動執行測試**。

### 7. 依賴管理
- **統一用 go modules**，嚴禁手動修改 vendor/。
- **每次依賴變動必須 go mod tidy && go mod vendor 並提交**。
- **禁止使用未經審查的第三方套件**。

### 8. PR/Code Review 流程
- **每個功能/修正必須走 Pull Request 流程**。
- **必須有至少一位 reviewer 通過才可合併**。
- **PR 描述需明確，包含背景、變更內容、測試方式**。
- **Reviewer 應檢查：命名、註釋、結構、錯誤處理、log、測試、依賴**。

### 9. 其它最佳實踐
- **避免全域變數**，除非必要（如單例 logger）。
- **多用 interface，便於測試與擴展**。
- **每個 package 只暴露必要的公開方法**。
- **保持函數短小，單一職責**。
- **善用 context 傳遞請求範圍資料（如 traceId）**。
- **敏感資訊（密碼、token）嚴禁硬編碼**。

---

如有疑問，請參考本文件或聯繫技術負責人。
