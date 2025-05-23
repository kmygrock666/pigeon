# Wolf微服務框架

Wolf是一個基於Golang的微服務框架,專注於高併發、高可用、易擴展的服務開發。本框架整合了常用的微服務組件,並提供了完整的監控告警、性能優化、安全措施等解決方案。

## 功能特點

- 🚀 高併發支持: 基於Golang的goroutine和channel機制
- 🔒 安全性: 內建認證授權、數據加密等安全措施
- 📊 監控告警: 整合Prometheus + Grafana監控方案
- 🔄 可擴展性: 模塊化設計,易於擴展
- 🛡️ 高可用: 支持服務發現、負載均衡、熔斷降級
- 📝 完整文檔: 詳細的開發文檔和最佳實踐指南
- 🔌 雙協議支持: 同時支持 RESTful API 和 gRPC 服務
- 📚 API文檔: 自動生成 Swagger 和 gRPC 文檔

## 技術棧

- 核心語言: Golang 1.21+
- 數據庫:
  - MySQL 8.0+
  - GORM v1.25.0+
- 緩存:
  - Redis 7.0+
  - go-redis/v9 v9.0.0+
- 容器化: Docker + Kubernetes
- 監控: Prometheus + Grafana
- 日誌:
  - Zap (uber-go/zap v1.27.0+)
  - GCP Logging 兼容
  - Loki + Grafana
- API:
  - RESTful (Gin v1.9.0+)
  - gRPC (google.golang.org/grpc v1.60.0+)
  - Protocol Buffers (google.golang.org/protobuf v1.31.0+)
  - gRPC-Gateway (github.com/grpc-ecosystem/grpc-gateway v2.19.0+)
  - Swagger文檔

## 快速開始

### 環境要求

- Go 1.21+
- Docker 20.10+
- Kubernetes 1.24+
- MySQL 8.0+
- Redis 7.0+
- Protocol Buffers Compiler (protoc)
- Go plugins for protoc:
  - protoc-gen-go
  - protoc-gen-go-grpc
  - protoc-gen-grpc-gateway

### 安裝

```bash
# 克隆專案
git clone https://github.com/your-org/pigeon.git

# 進入專案目錄
cd pigeon

# 安裝依賴
go mod download

# 安裝 protoc 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
```

### 配置

1. 複製配置文件模板:

```bash
cp config/config.example.yaml config/config.yaml
```

2. 修改配置文件:

```yaml
service:
  http_port: 8080  # RESTful API端口
  grpc_port: 9090  # gRPC服務端口
  log_level: info

database:
  host: localhost
  port: 3306
  user: root
  password: your-password
  database: pigeon
  charset: utf8mb4
  collation: utf8mb4_unicode_ci
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600
  conn_max_idletime: 600

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 100
  min_idle_conns: 10
  dial_timeout: 5
  read_timeout: 3
  write_timeout: 3
  pool_timeout: 4
```

### 運行

```bash
# 本地運行
go run cmd/server/main.go

# Docker運行
docker build -f docker/Dockerfile -t pigeon-service .
docker run -p 8080:8080 -p 9090:9090 pigeon-service

# Kubernetes部署
# 請參考 SRE/平台團隊提供的部署說明
```

## 專案結構

```
pigeon/
├── api/              # API 定義(包含 proto 文件)
├── cmd/              # 主程序入口
│   ├── server/      # 服務器入口
│   └── migrate/     # 數據庫遷移命令
├── internal/         # 內部代碼
│   ├── api/         # API 實現
│   │   ├── routes/  # 路由定義
│   │   └── handler/ # 處理器
│   ├── config/      # 配置管理
│   ├── db/          # 數據庫處理
│   ├── di/          # 依賴注入
│   ├── errors/      # 錯誤處理
│   ├── log/         # 日誌處理
│   ├── middleware/  # 中間件
│   ├── model/       # 數據模型
│   ├── repository/  # 數據訪問層
│   │   ├── mysql/   # MySQL 實現
│   │   └── redis/   # Redis 實現
│   ├── server/      # 服務器實現
│   ├── service/     # 業務邏輯層
│   └── util/        # 工具函數
├── config/          # 配置文件
├── docs/           # 文檔
└── docker/         # Docker 相關文件
```

### 目錄說明

#### api/
- `proto/`: Protocol Buffers 定義,包含 gRPC 服務和消息定義

#### cmd/
- `server/`: 主程序入口,包含服務啟動和初始化邏輯
- `migrate/`: 數據庫遷移命令,用於執行數據庫結構的變更

#### internal/
- `api/`: API 實現
  - `routes/`: 路由定義
  - `handler/`: HTTP 和 gRPC 處理器
- `config/`: 配置管理,處理配置文件的加載和解析
- `db/`: 數據庫處理,包含數據庫連接池和事務管理
- `di/`: 依賴注入,管理服務的依賴關係
- `errors/`: 錯誤處理,定義業務錯誤和錯誤處理邏輯
- `log/`: 日誌處理
  - 基於 Zap 的結構化日誌
  - 支持 GCP Logging 標準
  - 支持追蹤 ID 和自定義欄位
- `middleware/`: 中間件,包含認證、日誌、監控等中間件
- `model/`: 數據模型,定義數據庫模型和驗證規則
- `repository/`: 數據訪問層
  - `mysql/`: MySQL 數據庫實現
  - `redis/`: Redis 緩存實現
- `server/`: 服務器實現,包含 HTTP 和 gRPC 服務器
- `service/`: 業務邏輯層,實現核心業務邏輯
- `util/`: 工具函數,僅存放通用工具和輔助函數

#### config/
- 配置文件目錄,包含不同環境的配置文件

#### docs/
- 文檔目錄,包含開發指南、API文檔等

#### docker/
- Dockerfile 和相關容器配置

## 開發指南

### 日誌使用

Wolf框架使用 Zap 作為日誌庫,並支持 GCP Logging 標準:

```go
// 創建日誌實例
logger := log.New(&log.Config{
    Level:      "info",
    TimeFormat: zapcore.RFC3339NanoTimeEncoder,
    CallerSkip: 1,
})

// 使用日誌
logger.Info("這是一條信息日誌",
    zap.String("key", "value"),
    log.TraceFieldFromContext(ctx),
)
```

### 數據庫使用

框架提供了 MySQL 和 Redis 的封裝:

```go
// MySQL
db, err := mysql.New(cfg)
if err != nil {
    log.Fatal("無法連接到數據庫", zap.Error(err))
}
defer db.Close()

// Redis
redis, err := redis.New(cfg)
if err != nil {
    log.Fatal("無法連接到Redis", zap.Error(err))
}
defer redis.Close()
```

### 路由註冊

路由註冊在 `internal/api/routes` 中統一管理:

```go
func RegisterRoutes(r *gin.RouterGroup) {
    // 註冊公開路由
    public := r.Group("")
    public.Use(PublicMiddleware()...)
    RegisterPublicRoutes(public)

    // 註冊需要認證的路由
    auth := r.Group("")
    auth.Use(AuthMiddleware()...)
    RegisterAuthRoutes(auth)
}
```

## 文檔

- [開發文檔](docs/development.md)

## TraceId 全鏈路串接與日誌查詢

本框架自動支援 GCP TraceId 全鏈路串接，無論是 RESTful API、gRPC 還是 SQL log，皆會自動帶上 traceId，並以 GCP Logging 標準格式輸出。

### TraceId 串接流程
- HTTP 請求：自動從 `X-Cloud-Trace-Context` header 取得 traceId，若無則自動生成。
- gRPC 請求：自動從 metadata 取得 traceId，若無則自動生成。
- SQL 操作：GORM logger 會自動從 context 取 traceId，並寫入每一條 SQL log。
- log 格式：所有 log 皆包含 `logging.googleapis.com/trace` 欄位，GCP Logging/Trace 可直接串查。

### 範例 log 輸出
```json
{
  "time": "2024-06-01T12:34:56.789Z",
  "severity": "INFO",
  "message": "user login",
  "user_id": "u001",
  "logging.googleapis.com/trace": "projects/your-gcp-project/traces/abcdef123456"
}
```

### SQL log 也會自動帶 traceId
```json
{
  "time": "2024-06-01T12:34:57.123Z",
  "severity": "INFO",
  "message": "gorm trace",
  "sql": "SELECT * FROM users WHERE id = ?",
  "rows": 1,
  "elapsed": "2ms",
  "logging.googleapis.com/trace": "projects/your-gcp-project/traces/abcdef123456"
}
```

### 查詢建議
- 在 GCP Logging 搜尋 traceId，可串查 API/gRPC/SQL 全鏈路。
- 也可在 GCP Trace 直接點擊 log 進行全鏈路追蹤。
