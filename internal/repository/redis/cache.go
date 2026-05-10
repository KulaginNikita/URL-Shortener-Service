package redis

import (
	"context"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

type LinkCache struct {
	client *goredis.Client
	ttl    time.Duration
}

func NewLinkCache(client *goredis.Client, ttl time.Duration) *LinkCache {
	return &LinkCache{client: client, ttl: ttl}
}

func (c *LinkCache) Get(ctx context.Context, shortCode string) (string, error) {
	return c.client.Get(ctx, cacheKey(shortCode)).Result()
}

func (c *LinkCache) Set(ctx context.Context, shortCode string, originalURL string) error {
	return c.client.Set(ctx, cacheKey(shortCode), originalURL, c.ttl).Err()
}

func cacheKey(shortCode string) string {
	return "link:" + shortCode
}
