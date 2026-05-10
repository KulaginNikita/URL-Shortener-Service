package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/url-shortener-simple/internal/domain"
)

type fakeRepo struct {
	links map[string]*domain.Link
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{links: make(map[string]*domain.Link)}
}

func (r *fakeRepo) Create(_ context.Context, link *domain.Link) error {
	if _, exists := r.links[link.ShortCode]; exists {
		return domain.ErrShortCodeExists
	}
	copy := *link
	copy.ID = int64(len(r.links) + 1)
	copy.CreatedAt = time.Now()
	r.links[copy.ShortCode] = &copy
	link.ID = copy.ID
	link.CreatedAt = copy.CreatedAt
	return nil
}

func (r *fakeRepo) GetByShortCode(_ context.Context, shortCode string) (*domain.Link, error) {
	link, ok := r.links[shortCode]
	if !ok {
		return nil, domain.ErrLinkNotFound
	}
	copy := *link
	return &copy, nil
}

type fakeCache struct {
	values map[string]string
}

func newFakeCache() *fakeCache {
	return &fakeCache{values: make(map[string]string)}
}

func (c *fakeCache) Get(_ context.Context, shortCode string) (string, error) {
	value, ok := c.values[shortCode]
	if !ok {
		return "", errors.New("cache miss")
	}
	return value, nil
}

func (c *fakeCache) Set(_ context.Context, shortCode string, originalURL string) error {
	c.values[shortCode] = originalURL
	return nil
}

func TestShortenWithCustomCode(t *testing.T) {
	repo := newFakeRepo()
	cache := newFakeCache()
	svc := NewLinkService(repo, cache, nil)

	link, err := svc.Shorten(context.Background(), "https://example.com", "example")
	if err != nil {
		t.Fatalf("Shorten() error = %v", err)
	}

	if link.ShortCode != "example" {
		t.Fatalf("expected custom code example, got %q", link.ShortCode)
	}
	if cache.values["example"] != "https://example.com" {
		t.Fatalf("expected link to be cached")
	}
}

func TestShortenRejectsInvalidURL(t *testing.T) {
	svc := NewLinkService(newFakeRepo(), nil, nil)

	_, err := svc.Shorten(context.Background(), "ftp://example.com", "")
	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestResolveUsesCache(t *testing.T) {
	repo := newFakeRepo()
	cache := newFakeCache()
	cache.values["abc"] = "https://cached.example.com"
	svc := NewLinkService(repo, cache, nil)

	url, err := svc.Resolve(context.Background(), "abc")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if url != "https://cached.example.com" {
		t.Fatalf("expected cached URL, got %q", url)
	}
}
