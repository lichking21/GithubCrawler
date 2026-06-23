package storage

import "github.com/redis/go-redis/v9"

type RedisClient struct {
	client *redis.Client
}
