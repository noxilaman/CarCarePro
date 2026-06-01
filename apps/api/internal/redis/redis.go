package redis

import (
	"github.com/go-redis/redis/v8"

	"carcarepro/apps/api/internal/config"
)

type Client = *redis.Client

func NewClient(cfg config.Config) Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
}
