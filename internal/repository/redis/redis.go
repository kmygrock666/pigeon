package redis

import (
	"context"
	"fmt"
	"time"

	"pigeon/internal/config"

	"github.com/redis/go-redis/v9"
)

// Client Redis 客戶端
type Client struct {
	*redis.Client
}

// New 創建 Redis 客戶端
func New(cfg *config.RedisConfig) (*Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 測試連線
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{client}, nil
}

// Close 關閉 Redis 連線
func (c *Client) Close() error {
	return c.Client.Close()
}
