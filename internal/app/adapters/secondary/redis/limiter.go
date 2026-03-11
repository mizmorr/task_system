package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func limitKey(id uuid.UUID, window int64) string {
	return fmt.Sprintf("ratelimit:user:%s:%d", id, window)
}

func (c *Cache) Allow(ctx context.Context, id uuid.UUID) (bool, error) {
	window := time.Now().Unix() / 60
	key := limitKey(id, window)

	requestCount, err := c.client.Incr(ctx, key)
	if err != nil {
		return false, err
	}
	if requestCount == 1 {
		if err := c.client.Expire(ctx, key, time.Minute); err != nil {
			return false, err
		}
	}
	if c.requestLimit < requestCount {
		return false, nil
	}

	return true, nil
}
