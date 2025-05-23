package cache

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config Redis配置
type Config struct {
	Host         string
	Port         int
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	DialTimeout  int
	ReadTimeout  int
	WriteTimeout int
	PoolTimeout  int
}

// Cache Redis緩存實例
type Cache struct {
	*redis.Client
}

// New 創建Redis實例
func New(cfg *Config) *Cache {
	// 創建Redis客戶端
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Host + ":" + strconv.Itoa(cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  time.Duration(cfg.DialTimeout) * time.Second,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
		PoolTimeout:  time.Duration(cfg.PoolTimeout) * time.Second,
	})

	return &Cache{client}
}

// Set 設置緩存
func (c *Cache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.Client.Set(ctx, key, value, expiration).Err()
}

// Get 獲取緩存
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.Client.Get(ctx, key).Result()
}

// Delete 刪除緩存
func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	return c.Client.Del(ctx, keys...).Err()
}

// Exists 檢查緩存是否存在
func (c *Cache) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.Client.Exists(ctx, keys...).Result()
}

// Expire 設置過期時間
func (c *Cache) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return c.Client.Expire(ctx, key, expiration).Err()
}

// Lock 分佈式鎖
func (c *Cache) Lock(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return c.Client.SetNX(ctx, key, "1", expiration).Result()
}

// Unlock 釋放鎖
func (c *Cache) Unlock(ctx context.Context, key string) error {
	return c.Client.Del(ctx, key).Err()
}

// Close 關閉Redis連接
func (c *Cache) Close() error {
	return c.Client.Close()
}
