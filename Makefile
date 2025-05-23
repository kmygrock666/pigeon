# Go 相關變量
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOVET=$(GOCMD) vet
GOLINT=golangci-lint
GOFMT=gofmt
GOCOVER=$(GOCMD) tool cover

# 專案相關變量
BINARY_NAME=pigeon
MAIN_PATH=cmd/server/main.go
MIGRATE_PATH=cmd/migrate/main.go
CONFIG_PATH=config/config.yaml
PROTO_PATH=api/proto
DOCKER_IMAGE=pigeon-api
DOCKER_TAG=latest

# 開發工具版本
GOLANGCI_LINT_VERSION=v1.55.2
AIR_VERSION=v1.49.0
MIGRATE_VERSION=v4.16.2
SWAG_VERSION=v1.8.12

# 默認目標
.PHONY: all
all: fmt lint test build

# 安裝開發工具
.PHONY: install-tools
install-tools:
	@echo "正在安裝開發工具..."
	@if ! command -v golangci-lint >/dev/null 2>&1; then \
		echo "安裝 golangci-lint..."; \
		if [ "$(shell uname)" = "Darwin" ]; then \
			brew install golangci-lint; \
		else \
			curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION); \
		fi \
	fi
	@if ! command -v air >/dev/null 2>&1; then \
		echo "安裝 air..."; \
		go install github.com/cosmtrek/air@$(AIR_VERSION); \
	fi
	@if ! command -v migrate >/dev/null 2>&1; then \
		echo "安裝 migrate..."; \
		go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION); \
	fi
	@if ! command -v swag >/dev/null 2>&1; then \
		echo "安裝 swag..."; \
		go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION); \
	fi
	@echo "開發工具安裝完成！"

# 格式化代碼
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@$(GOFMT) -w ./...

# 運行linter
.PHONY: lint
lint:
	@echo "Running linter..."
	@$(GOLINT) run ./...

# 運行測試
.PHONY: test
test:
	@echo "Running tests..."
	@$(GOTEST) -v -race -cover ./...

# 生成測試覆蓋率報告
.PHONY: coverage
coverage:
	@echo "Generating coverage report..."
	@$(GOTEST) -coverprofile=coverage.out ./...
	@$(GOCOVER) -html=coverage.out

# 構建應用
.PHONY: build
build:
	@echo "Building application..."
	@$(GOBUILD) -o bin/$(BINARY_NAME) $(MAIN_PATH)

# 運行應用
.PHONY: run
run:
	@echo "Running application..."
	@$(GOBUILD) -o bin/$(BINARY_NAME) $(MAIN_PATH)
	./bin/$(BINARY_NAME) -config $(CONFIG_PATH)

# 清理構建文件
.PHONY: clean
clean:
	@echo "Cleaning build files..."
	@$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf bin/
	rm -f coverage.out

# 數據庫遷移
.PHONY: migrate-up
migrate-up:
	@echo "Running database migrations..."
	@$(GOCMD) run $(MIGRATE_PATH) -config $(CONFIG_PATH) -action up

.PHONY: migrate-down
migrate-down:
	@echo "Rolling back database migrations..."
	@$(GOCMD) run $(MIGRATE_PATH) -config $(CONFIG_PATH) -action down

# 生成API代碼
.PHONY: generate-api
generate-api:
	@echo "Generating API code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_PATH)/*.proto

# 安裝依賴
.PHONY: install-deps
install-deps:
	@echo "Installing dependencies..."
	@$(GOMOD) download
	@$(GOMOD) tidy
	@$(GOMOD) vendor
	@$(GOCMD) install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@$(GOCMD) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@$(GOCMD) install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	@$(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Docker 相關命令
.PHONY: docker-build
docker-build:
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

.PHONY: docker-run
docker-run:
	docker run -p 8080:8080 $(DOCKER_IMAGE):$(DOCKER_TAG)

# 生成 API 文檔
.PHONY: swagger
swagger: install-tools
	@if ! command -v swag >/dev/null 2>&1; then \
		echo "錯誤：swag 未安裝，請先運行 'make install-tools'"; \
		exit 1; \
	fi
	swag init -g $(MAIN_PATH) -o ./docs

# 幫助信息
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all            - 運行fmt、lint、test和build"
	@echo "  fmt           - 格式化代碼"
	@echo "  lint          - 運行linter"
	@echo "  test          - 運行測試"
	@echo "  coverage      - 生成測試覆蓋率報告"
	@echo "  build         - 構建應用"
	@echo "  run           - 運行應用"
	@echo "  clean         - 清理構建文件"
	@echo "  migrate-up    - 執行數據庫遷移"
	@echo "  migrate-down  - 回滾數據庫遷移"
	@echo "  generate-api  - 生成API代碼"
	@echo "  install-deps  - 安裝依賴"
	@echo "  install-tools - 安裝開發工具"
	@echo "  docker-build  - 構建 Docker 鏡像"
	@echo "  docker-run    - 運行 Docker 容器"
	@echo "  swagger       - 生成 API 文檔"
