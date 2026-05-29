package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/url-shortener/internal/domain"
)

type fakeRepo struct {
	mu          sync.Mutex
	createCalls int
	getCalls    int
	createErrs  []error
	links       map[string]*domain.Link
	clicks      []domain.ClickInfo
}

func (r *fakeRepo) Create(_ context.Context, link *domain.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.createCalls++
	if len(r.createErrs) > 0 {
		err := r.createErrs[0]
		r.createErrs = r.createErrs[1:]
		if err != nil {
			return err
		}
	}
	if r.links == nil {
		r.links = make(map[string]*domain.Link)
	}
	link.ID = int64(len(r.links) + 1)
	link.CreatedAt = time.Now()
	copy := *link
	r.links[link.ShortCode] = &copy
	return nil
}

func (r *fakeRepo) GetByShortCode(_ context.Context, shortCode string) (*domain.Link, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.getCalls++
	link, ok := r.links[shortCode]
	if !ok {
		return nil, domain.ErrLinkNotFound
	}
	copy := *link
	return &copy, nil
}

func (r *fakeRepo) SaveClick(_ context.Context, click *domain.Click) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.clicks = append(r.clicks, domain.ClickInfo{
		UserAgent: click.UserAgent,
		IP:        click.IP,
		CreatedAt: time.Now(),
	})
	return nil
}

func (r *fakeRepo) GetClicks(context.Context, int64) ([]domain.ClickInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.clicks, nil
}

func (r *fakeRepo) GetClicksByDay(context.Context, int64) ([]domain.DayStat, error) {
	return nil, nil
}

func (r *fakeRepo) GetClicksByMonth(context.Context, int64) ([]domain.MonthStat, error) {
	return nil, nil
}

func (r *fakeRepo) GetClicksByUserAgent(context.Context, int64) ([]domain.UserAgentStat, error) {
	return nil, nil
}

func (r *fakeRepo) CountClicks(context.Context, int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.clicks), nil
}

type fakeCache struct {
	values map[string]*domain.Link
}

func (c *fakeCache) Get(_ context.Context, shortCode string) (*domain.Link, error) {
	value, ok := c.values[shortCode]
	if !ok {
		return nil, errors.New("cache miss")
	}
	copy := *value
	return &copy, nil
}

func (c *fakeCache) Set(_ context.Context, link *domain.Link) error {
	if c.values == nil {
		c.values = make(map[string]*domain.Link)
	}
	copy := *link
	c.values[link.ShortCode] = &copy
	return nil
}

func (c *fakeCache) Delete(_ context.Context, shortCode string) error {
	delete(c.values, shortCode)
	return nil
}

func TestShortenRetriesGeneratedCodeCollision(t *testing.T) {
	repo := &fakeRepo{createErrs: []error{domain.ErrShortCodeExists, nil}}
	cache := &fakeCache{}
	svc := NewLinkService(repo, cache, nopLogger{})

	link, err := svc.Shorten(context.Background(), "https://example.com/path", "")
	if err != nil {
		t.Fatalf("Shorten returned error: %v", err)
	}
	if repo.createCalls != 2 {
		t.Fatalf("Create calls = %d, want 2", repo.createCalls)
	}
	if link.ShortCode == "" {
		t.Fatal("short code is empty")
	}
	if got := cache.values[link.ShortCode]; got.OriginalURL != link.OriginalURL || got.ID != link.ID {
		t.Fatalf("cached link = %+v, want id=%d url=%q", got, link.ID, link.OriginalURL)
	}
}

func TestShortenDoesNotRetryCustomCodeCollision(t *testing.T) {
	repo := &fakeRepo{createErrs: []error{domain.ErrShortCodeExists}}
	svc := NewLinkService(repo, nil, nopLogger{})

	_, err := svc.Shorten(context.Background(), "https://example.com", "taken")
	if !errors.Is(err, domain.ErrShortCodeExists) {
		t.Fatalf("error = %v, want ErrShortCodeExists", err)
	}
	if repo.createCalls != 1 {
		t.Fatalf("Create calls = %d, want 1", repo.createCalls)
	}
}

func TestResolveRejectsInvalidShortCode(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewLinkService(repo, nil, nopLogger{})

	_, err := svc.Resolve(context.Background(), "../bad", "ua", "127.0.0.1")
	if !errors.Is(err, domain.ErrShortCodeInvalid) {
		t.Fatalf("error = %v, want ErrShortCodeInvalid", err)
	}
}

func TestResolveCacheHitRecordsClickWithoutPostgresLookup(t *testing.T) {
	repo := &fakeRepo{}
	cache := &fakeCache{values: map[string]*domain.Link{
		"abc": {
			ID:          42,
			ShortCode:   "abc",
			OriginalURL: "https://example.com/cached",
		},
	}}
	svc := NewLinkService(repo, cache, nopLogger{})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = svc.Close(ctx)
	}()

	got, err := svc.Resolve(context.Background(), "abc", "ua", "1.2.3.4")
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if got != "https://example.com/cached" {
		t.Fatalf("url = %q, want cached url", got)
	}

	eventually(t, func() bool {
		repo.mu.Lock()
		defer repo.mu.Unlock()
		return len(repo.clicks) == 1
	})

	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.getCalls != 0 {
		t.Fatalf("GetByShortCode calls = %d, want 0", repo.getCalls)
	}
}

func TestShortenRejectsUnsafeRedirectTargets(t *testing.T) {
	tests := []string{
		"http://localhost/path",
		"http://127.0.0.1/path",
		"http://10.0.0.1/path",
		"http://172.16.1.1/path",
		"http://192.168.1.1/path",
		"http://[::1]/path",
		"https://" + strings.Repeat("a", maxOriginalURLLen) + ".com",
	}

	for _, rawURL := range tests {
		t.Run(rawURL, func(t *testing.T) {
			svc := NewLinkService(&fakeRepo{}, nil, nopLogger{})
			defer func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				_ = svc.Close(ctx)
			}()

			_, err := svc.Shorten(context.Background(), rawURL, "")
			if !errors.Is(err, domain.ErrInvalidURL) {
				t.Fatalf("error = %v, want ErrInvalidURL", err)
			}
		})
	}
}

func eventually(t *testing.T, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition was not met before deadline")
}

type nopLogger struct{}

func (nopLogger) Debug(string, ...any)                                           {}
func (nopLogger) Info(string, ...any)                                            {}
func (nopLogger) Warn(string, ...any)                                            {}
func (nopLogger) Error(string, ...any)                                           {}
func (nopLogger) Debugw(string, ...any)                                          {}
func (nopLogger) Infow(string, ...any)                                           {}
func (nopLogger) Warnw(string, ...any)                                           {}
func (nopLogger) Errorw(string, ...any)                                          {}
func (n nopLogger) Ctx(context.Context) logger.Logger                            { return n }
func (n nopLogger) With(...any) logger.Logger                                    { return n }
func (n nopLogger) WithGroup(string) logger.Logger                               { return n }
func (nopLogger) LogRequest(context.Context, string, string, int, time.Duration) {}
func (nopLogger) Log(logger.Level, string, ...logger.Attr)                       {}
func (nopLogger) LogAttrs(context.Context, logger.Level, string, ...logger.Attr) {}
