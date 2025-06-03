package di

import (
	"context"
	"pigeon/internal/config"
	logpkg "pigeon/internal/log"
	"pigeon/internal/repository/mysql"
	"pigeon/internal/repository/redis"
	httpservice "pigeon/internal/service/http_service"
	"runtime/debug"
	"sync"

	"github.com/google/uuid"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
)

var (
	// globalContainer 全局依賴注入容器
	globalContainer *Container
)

const (
	TelegramBots = "telegramBots"
)

// Container 依賴注入容器
type Container struct {
	config      *config.Config
	logger      logpkg.Logger
	dbs         map[string]*mysql.DB
	redises     map[string]*redis.Client
	grpc        map[string]*grpc.ClientConn
	httpClients map[string]*httpservice.HttpClientWrapper
	services    map[string]interface{}
	mu          sync.RWMutex
}

// containerKey 用於 context 的 key
type containerKey struct{}

// New 創建依賴注入容器
func New(cfg *config.Config) (*Container, error) {
	// 創建日誌實例
	log := logpkg.New(&logpkg.Config{
		Level:      cfg.Log.Level,
		TimeFormat: zapcore.RFC3339NanoTimeEncoder,
		CallerSkip: 1,
	})

	container := &Container{
		config:      cfg,
		logger:      log,
		dbs:         make(map[string]*mysql.DB),
		redises:     make(map[string]*redis.Client),
		grpc:        make(map[string]*grpc.ClientConn),
		httpClients: make(map[string]*httpservice.HttpClientWrapper),
		services:    make(map[string]interface{}),
	}

	if len(cfg.Database) > 0 {
		// 初始化資料庫連線
		for name, dbCfg := range cfg.Database {
			db, err := mysql.New(&dbCfg)
			if err != nil {
				return nil, err
			}
			container.dbs[name] = db
		}
	}

	if len(cfg.Redis) > 0 {
		// 初始化 Redis 連線
		for name, redisCfg := range cfg.Redis {
			client, err := redis.New(&redisCfg)
			if err != nil {
				return nil, err
			}
			container.redises[name] = client
		}
	}

	// 設置全局容器
	globalContainer = container

	return container, nil
}

// Close 關閉所有連線
func (c *Container) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 關閉所有資料庫連線
	for _, db := range c.dbs {
		db.Close()
	}

	// 關閉所有 Redis 連線
	for _, client := range c.redises {
		client.Close()
	}
}

// GetConfig 獲取配置
func (c *Container) GetConfig() *config.Config {
	return c.config
}

// GetLogger 獲取日誌實例
func (c *Container) GetLogger() logpkg.Logger {
	return c.logger
}

// GetDB 獲取指定名稱的資料庫連線
func (c *Container) GetDB(name string) *mysql.DB {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dbs[name]
}

// GetRedis 獲取指定名稱的 Redis 連線
func (c *Container) GetRedis(name string) *redis.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.redises[name]
}

// GetGrpc 獲取指定名稱的 grpc 連線
func (c *Container) GetGrpc(name string) *grpc.ClientConn {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.grpc[name]
}

// GetHttpClient 獲取指定名稱的 http client
func (c *Container) GetHttpClient(name string) *httpservice.HttpClientWrapper {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.httpClients[name]
}

// GetServices 獲取所有 services
func (c *Container) GetServices(name string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.services[name]
}

// AddDB 添加新的資料庫連線
func (c *Container) AddDB(name string, db *mysql.DB) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dbs[name] = db
}

// AddRedis 添加新的 Redis 連線
func (c *Container) AddRedis(name string, client *redis.Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.redises[name] = client
}

// AddGrpc 添加新的 grpc 連線
func (c *Container) AddGrpc(name string, client *grpc.ClientConn) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.grpc[name] = client
}

// AddHttpClient 添加新的 http client
func (c *Container) AddHttpClient(name string, client *httpservice.HttpClientWrapper) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.httpClients[name] = client
}

// AddService 添加新的 service
func (c *Container) AddService(name string, service interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[name] = service
}

// RemoveDB 移除指定的資料庫連線
func (c *Container) RemoveDB(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if db, ok := c.dbs[name]; ok {
		db.Close()
		delete(c.dbs, name)
	}
}

// RemoveRedis 移除指定的 Redis 連線
func (c *Container) RemoveRedis(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if client, ok := c.redises[name]; ok {
		client.Close()
		delete(c.redises, name)
	}
}

// GetGlobalContainer 獲取全局容器
func GetGlobalContainer() *Container {
	return globalContainer
}

// WithContainer 將 container 注入到 context 中
func WithContainer(ctx context.Context, container *Container) context.Context {
	return context.WithValue(ctx, containerKey{}, container)
}

// FromContext 從 context 中獲取 container
func FromContext(ctx context.Context) *Container {
	if container, ok := ctx.Value(containerKey{}).(*Container); ok {
		return container
	}
	return nil
}

// GenerateRequestID 生成請求ID
func GenerateRequestID() string {
	return uuid.New().String()
}

// GetStack 獲取堆疊追蹤
func GetStack() string {
	return string(debug.Stack())
}
