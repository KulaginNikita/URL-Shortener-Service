package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	wbfredis "github.com/wb-go/wbf/redis"

	"github.com/KulaginNikita/url-shortener/internal/domain"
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

type cachedLink struct {
	ID          int64  `json:"id"`
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
}

func (c *LinkCache) Get(ctx context.Context, shortCode string) (*domain.Link, error) {
	raw, err := c.client.Get(ctx, cacheKey(shortCode))
	if err != nil {
		return nil, err
	}

	var item cachedLink
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("decode cached link: %w", err)
	}

	return &domain.Link{
		ID:          item.ID,
		ShortCode:   item.ShortCode,
		OriginalURL: item.OriginalURL,
	}, nil
}

func (c *LinkCache) Set(ctx context.Context, link *domain.Link) error {
	item := cachedLink{
		ID:          link.ID,
		ShortCode:   link.ShortCode,
		OriginalURL: link.OriginalURL,
	}
	payload, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("encode cached link: %w", err)
	}

	return c.client.SetWithExpiration(ctx, cacheKey(link.ShortCode), string(payload), c.ttl)
}

func (c *LinkCache) Delete(ctx context.Context, shortCode string) error {
	return c.client.Del(ctx, cacheKey(shortCode))
}

func cacheKey(shortCode string) string {
	return "link:" + shortCode
}
