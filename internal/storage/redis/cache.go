package storage

import (
	"context"
	"fmt"
)

func (rc *RedisClient) IsNewProject(ctx context.Context, repoUrl string) (bool, error) {
	is_new, err := rc.client.SetNX(ctx, repoUrl, "queued", 0).Result()
	if err != nil {
		return false, fmt.Errorf("Failed to get SetNX result")
	}

	return is_new, nil
}
