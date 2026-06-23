package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(url string) (*RedisClient, error) {
	rclient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rclient.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("Failed to connect to redis: %q", err)
	}

	return &RedisClient{client: rclient}, nil
}
