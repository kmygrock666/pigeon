# 構建階段
FROM golang:1.23-alpine AS builder

# 設置工作目錄
WORKDIR /app

# 安裝構建依賴
RUN apk add --no-cache git make gcc musl-dev

# 複製 go.mod 和 go.sum
COPY go.mod go.sum ./

# 下載依賴
RUN go mod download

# 複製源代碼
COPY . .

# 構建應用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o pigeon-api ./cmd/server

# 運行階段
FROM alpine:3.18

# 安裝運行時依賴
RUN apk add --no-cache ca-certificates tzdata

# 設置時區
ENV TZ=Asia/Shanghai

# 創建非 root 用戶
RUN adduser -D -g '' appuser

# 設置工作目錄
WORKDIR /app

# 從構建階段複製二進制文件
COPY --from=builder /app/pigeon-api .

# 複製配置文件
COPY --from=builder /app/config/config.yaml ./config/

# 設置權限
RUN chown -R appuser:appuser /app

# 切換到非 root 用戶
USER appuser

# 暴露端口
EXPOSE 8080 9090

# 健康檢查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# 設置環境變量
ENV GIN_MODE=release

# 運行應用
CMD ["./pigeon-api"] 