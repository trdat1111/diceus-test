package redis

import (
	"diceus-test/internal/config"
	"fmt"

	"github.com/go-redis/redis/v8"
)

// Wrapper to make redis.Client implement our interface
type Client struct {
	*redis.Client
}

var _ RedisInterface = (*Client)(nil)

func NewRedisClient(cfg *config.RedisConfig) *Client {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	
	return &Client{Client: client}
}