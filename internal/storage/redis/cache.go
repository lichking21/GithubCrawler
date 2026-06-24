package storage

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func (rc *RedisClient) FilterNewProjects(ctx context.Context, urls []string) ([]string, error) {
	pipe := rc.client.Pipeline()
	cmds := make(map[string]*redis.BoolCmd)

	for _, u := range urls {
		cmds[u] = pipe.SetNX(ctx, u, "queued", 0)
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
