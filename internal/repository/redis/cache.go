package redis

import (
	"context"
	"time"

	wbfredis "github.com/wb-go/wbf/redis"
)

type LinkCache struct {
	client *wbfredis.Client
	ttl    time.Duration
}

func NewLinkCache(client *wbfredis.Client, ttlSeconds int) *LinkCache {
	return &LinkCache{
		client: client,
		ttl:    time.Duration(ttlSeconds) * time.Second,
	}
}

func (c *LinkCache) Get(ctx context.Context, shortCode string) (string, error) {
	return c.client.Get(ctx, cacheKey(shortCode))
}

func (c *LinkCache) Set(ctx context.Context, shortCode, originalURL string) error {
	return c.client.SetWithExpiration(ctx, cacheKey(shortCode), originalURL, c.ttl)
}

func (c *LinkCache) Delete(ctx context.Context, shortCode string) error {
	return c.client.Del(ctx, cacheKey(shortCode))
}

func cacheKey(shortCode string) string {
	return "link:" + shortCode
}
