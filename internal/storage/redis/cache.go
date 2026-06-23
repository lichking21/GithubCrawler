package storage

import (
	"context"
	"fmt"
)

func (rc *RedisClient) IsNewProject(ctx context.Context, title string) (bool, error) {
	is_new, err := rc.client.SetNX(ctx, title, "queued", 0).Result()
	if err != nil {
		return false, fmt.Errorf("Failed to get SetNX result")
	}

	return is_new, nil
}
