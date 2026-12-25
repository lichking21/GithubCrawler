package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func (rc *RedisClient) FilterNewProjects(ctx context.Context, urls []string) ([]string, error) {
	pipe := rc.client.Pipeline()
	cmds := make(map[string]*redis.BoolCmd)

	for _, u := range urls {
		cmds[u] = pipe.SetNX(ctx, "repo:"+u, "queued", time.Hour)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return nil, err
	}

	var filteredUrls []string
	for u, cmd := range cmds {
		if cmd.Val() {
			filteredUrls = append(filteredUrls, u)
		}
	}

	return filteredUrls, nil
}

func (rc *RedisClient) RemoveProjectUrl(ctx context.Context, url string) error {
	_, err := rc.client.Del(ctx, "repo:"+url).Result()
	if err != nil {
		return err
	}

	return nil
}

func (rc *RedisClient) ClearProjects(ctx context.Context) error {
	iter := rc.client.Scan(ctx, 0, "repo:*", 100).Iterator()

	for iter.Next(ctx) {
		if err := rc.client.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}

	return iter.Err()
}
