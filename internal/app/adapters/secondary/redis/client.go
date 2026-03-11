package redis

import (
	"time"

	"github.com/mizmorr/task_system/internal/app/application/usecases/tasks"
	"github.com/mizmorr/task_system/internal/pkg/redis"
)

type Cache struct {
	client *redis.CacheClient

	requestLimit int64
}

var _ tasks.Cache = (*Cache)(nil)

const ttl = 5 * time.Minute

const retries = 5

const requestLimit = 100

func NewCache(client *redis.CacheClient) *Cache {
	return &Cache{
		client:       client,
		requestLimit: requestLimit,
	}
}
