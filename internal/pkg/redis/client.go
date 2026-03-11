package redis

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

const baseHealthCheckInterval = 10 * time.Second

type CacheClient struct {
	redisClient *redis.Client
	log         *slog.Logger
}

func NewClient(ctx context.Context, opts *redis.Options, log *slog.Logger) (*CacheClient, error) {
	redisClient := redis.NewClient(opts)

	if err := redisotel.InstrumentTracing(redisClient); err != nil {
		return nil, err
	}
	if err := redisotel.InstrumentMetrics(redisClient); err != nil {
		return nil, err
	}

	c := &CacheClient{
		redisClient: redisClient,
		log:         log,
	}

	if err := c.Ping(ctx); err != nil {
		return nil, err
	}

	go c.healthCheck(ctx)

	return c, nil
}

func (c *CacheClient) Ping(ctx context.Context) error {
	return c.redisClient.Ping(ctx).Err()
}

func (c *CacheClient) Close() {
	if err := c.redisClient.Close(); err != nil {
		c.log.Error("failed to close redis client", "error", err)
	}
}

func (c *CacheClient) healthCheck(ctx context.Context) {
	ticker := time.NewTicker(baseHealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := c.redisClient.Ping(ctx).Err(); err != nil {
				c.log.ErrorContext(ctx, "redis health check failed", slog.String("error", err.Error()))
			} else {
				c.log.DebugContext(ctx, "redis health check ok")
			}
		}
	}
}

func (c *CacheClient) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := c.redisClient.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	return data, err
}

func (c *CacheClient) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return c.redisClient.Set(ctx, key, value, ttl).Err()
}

func (c *CacheClient) Del(ctx context.Context, keys ...string) error {
	return c.redisClient.Del(ctx, keys...).Err()
}

func (c *CacheClient) Pipeline(ctx context.Context, fn func(pipe redis.Pipeliner) error) error {
	_, err := c.redisClient.Pipelined(ctx, fn)
	return err
}

func (c *CacheClient) MGet(ctx context.Context, keys ...string) ([][]byte, error) {
	vals, err := c.redisClient.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	result := make([][]byte, len(vals))
	for i, v := range vals {
		if v != nil {
			result[i] = []byte(v.(string))
		}
	}
	return result, nil
}

func (c *CacheClient) Incr(ctx context.Context, key string) (int64, error) {
	return c.redisClient.Incr(ctx, key).Result()
}

func (c *CacheClient) GetInt(ctx context.Context, key string) (int64, bool, error) {
	val, err := c.redisClient.Get(ctx, key).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return val, true, nil
}

func (c *CacheClient) Watch(
	ctx context.Context,
	fn func(*redis.Tx) error,
	keysToWatch ...string,
) error {
	return c.redisClient.Watch(ctx, fn, keysToWatch...)
}

func (c *CacheClient) Expire(
	ctx context.Context,
	key string,
	expirationTime time.Duration,
) error {
	return c.redisClient.Expire(ctx, key, expirationTime).Err()
}
