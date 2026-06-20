package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheRepository implementa usecase.CacheRepository: cache de contexto de
// IA e contador de rate-limit, ambos compartilhados entre réplicas da API.
type CacheRepository struct {
	client *redis.Client
}

func NewCacheRepository(addr, password string, db int) *CacheRepository {
	return &CacheRepository{
		client: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		}),
	}
}

func (c *CacheRepository) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *CacheRepository) Set(ctx context.Context, key, value string, ttlSeconds int) error {
	return c.client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}

func (c *CacheRepository) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

func (c *CacheRepository) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}
