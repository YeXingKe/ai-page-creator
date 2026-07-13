package redisclient

import (
	"context"
	"time"

	"github.com/ai-page-creator/server/internal/config"
	"github.com/redis/go-redis/v9"
)

// New 创建并 ping 校验 Redis 客户端。
func New(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return client, nil
}
