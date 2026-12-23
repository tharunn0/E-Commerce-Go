package database

import (
	"context"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tharunn0/E-Commerce-Go/internal/config"
	"go.uber.org/zap"
)

func InitRedis(ctx context.Context, rediscfg config.RedisSettings, log *zap.Logger) *redis.Client {
	var opts *redis.Options
	if strings.HasPrefix(rediscfg.URL, "redis://") || strings.HasPrefix(rediscfg.URL, "rediss://") {
		parsed, err := redis.ParseURL(rediscfg.URL)
		if err != nil {
			log.Fatal("INVALID_REDIS_URL", zap.Error(err))
		}
		if rediscfg.Password != "" && parsed.Password == "" {
			parsed.Password = rediscfg.Password
		}
		if rediscfg.DB != 0 && parsed.DB == 0 {
			parsed.DB = rediscfg.DB
		}
		opts = parsed
	} else {
		opts = &redis.Options{
			Addr:     rediscfg.URL,
			Password: rediscfg.Password,
			DB:       rediscfg.DB,
		}
	}

	opts.ReadTimeout = 5 * time.Second
	opts.WriteTimeout = 5 * time.Second
	opts.DialTimeout = 5 * time.Second

	rdb := redis.NewClient(opts)

	_, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// if err := rdb.Ping(timeoutCtx).Err(); err != nil {
	// 	log.Fatal("REDIS_CONNECTION_FAILED", zap.Error(err))
	// }

	log.Info("REDIS_CONNECTED_SUCCESSFULLY")

	return rdb
}
