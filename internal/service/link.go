package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/url-shortener/internal/domain"
)

const (
	shortCodeLength     = 8
	maxGenerateAttempts = 5
	clickRecordTimeout  = 3 * time.Second
	clickQueueSize      = 1024
	clickWorkerCount    = 4
	maxOriginalURLLen   = 4096
	alphabet            = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var shortCodeRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type LinkRepository interface {
	Create(ctx context.Context, link *domain.Link) error
	GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error)
	SaveClick(ctx context.Context, click *domain.Click) error
	GetClicks(ctx context.Context, linkID int64) ([]domain.ClickInfo, error)
	GetClicksByDay(ctx context.Context, linkID int64) ([]domain.DayStat, error)
	GetClicksByMonth(ctx context.Context, linkID int64) ([]domain.MonthStat, error)
	GetClicksByUserAgent(ctx context.Context, linkID int64) ([]domain.UserAgentStat, error)
	CountClicks(ctx context.Context, linkID int64) (int, error)
}

type LinkCache interface {
	Get(ctx context.Context, shortCode string) (*domain.Link, error)
	Set(ctx context.Context, link *domain.Link) error
	Delete(ctx context.Context, shortCode string) error
}

type LinkService struct {
	repo        LinkRepository
	cache       LinkCache
	logger      logger.Logger
	clicks      chan clickEvent
	workersDone sync.WaitGroup
	closeOnce   sync.Once
	closeDone   chan struct{}
}

type clickEvent struct {
	linkID    int64
	shortCode string
	userAgent string
	ip        string
}

func NewLinkService(repo LinkRepository, cache LinkCache, log logger.Logger) *LinkService {
	s := &LinkService{
		repo:      repo,
		cache:     cache,
		logger:    log,
		clicks:    make(chan clickEvent, clickQueueSize),
		closeDone: make(chan struct{}),
	}

	for i := 0; i < clickWorkerCount; i++ {
		s.workersDone.Add(1)
		go s.clickWorker()
	}

	return s
}

func (s *LinkService) Close(ctx context.Context) error {
	s.closeOnce.Do(func() {
		close(s.clicks)
		go func() {
			s.workersDone.Wait()
			close(s.closeDone)
		}()
	})

	select {
	case <-s.closeDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *LinkService) Shorten(ctx context.Context, originalURL, customCode string) (*domain.Link, error) {
	originalURL = strings.TrimSpace(originalURL)
	customCode = strings.TrimSpace(customCode)

	if err := validateURL(originalURL); err != nil {
		return nil, err
	}

	if customCode != "" {
		if err := validateShortCode(customCode); err != nil {
			return nil, err
		}

		link := &domain.Link{
			ShortCode:   customCode,
			OriginalURL: originalURL,
		}
		if err := s.repo.Create(ctx, link); err != nil {
			return nil, err
		}
		s.cacheLink(ctx, link)
		return link, nil
	}

	for attempt := 0; attempt < maxGenerateAttempts; attempt++ {
		shortCode, err := generateShortCode()
		if err != nil {
			return nil, err
		}

		link := &domain.Link{
			ShortCode:   shortCode,
			OriginalURL: originalURL,
		}
		if err := s.repo.Create(ctx, link); err != nil {
			if errors.Is(err, domain.ErrShortCodeExists) {
				continue
			}
			return nil, err
		}

		s.cacheLink(ctx, link)
		return link, nil
	}

	return nil, fmt.Errorf("%w after %d attempts", domain.ErrShortCodeExists, maxGenerateAttempts)
}

func (s *LinkService) Resolve(ctx context.Context, shortCode, userAgent, ip string) (string, error) {
	shortCode = strings.TrimSpace(shortCode)
	if err := validateShortCode(shortCode); err != nil {
		return "", err
	}

	if s.cache != nil {
		cached, err := s.cache.Get(ctx, shortCode)
		if err == nil && cached != nil && cached.OriginalURL != "" {
			s.enqueueClick(cached.ID, shortCode, userAgent, ip)
			return cached.OriginalURL, nil
		}
	}

	link, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}

	if s.cache != nil {
		if err := s.cache.Set(ctx, link); err != nil {
			s.logger.Warn("failed to cache link", "short_code", shortCode, "error", err)
		}
	}

	s.enqueueClick(link.ID, shortCode, userAgent, ip)

	return link.OriginalURL, nil
}

func (s *LinkService) enqueueClick(linkID int64, shortCode, userAgent, ip string) {
	if linkID == 0 {
		s.logger.Warn("click skipped because link id is empty", "short_code", shortCode)
		return
	}

	event := clickEvent{
		linkID:    linkID,
		shortCode: shortCode,
		userAgent: userAgent,
		ip:        ip,
	}

	select {
	case s.clicks <- event:
	default:
		s.logger.Warn("click queue is full; dropping click", "short_code", shortCode)
	}
}

func (s *LinkService) clickWorker() {
	defer s.workersDone.Done()

	for event := range s.clicks {
		s.saveClick(event)
	}
}

func (s *LinkService) saveClick(event clickEvent) {
	ctx, cancel := context.WithTimeout(context.Background(), clickRecordTimeout)
	defer cancel()

	click := &domain.Click{
		LinkID:    event.linkID,
		UserAgent: event.userAgent,
		IP:        event.ip,
	}

	if err := s.repo.SaveClick(ctx, click); err != nil {
		s.logger.Error("failed to save click", "short_code", event.shortCode, "error", err)
	}
}

func (s *LinkService) GetAnalytics(ctx context.Context, shortCode string) (*domain.Analytics, error) {
	shortCode = strings.TrimSpace(shortCode)
	if err := validateShortCode(shortCode); err != nil {
		return nil, err
	}

	link, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	totalClicks, err := s.repo.CountClicks(ctx, link.ID)
	if err != nil {
		return nil, err
	}

	clicks, err := s.repo.GetClicks(ctx, link.ID)
	if err != nil {
		return nil, err
	}

	byDay, err := s.repo.GetClicksByDay(ctx, link.ID)
	if err != nil {
		return nil, err
	}

	byMonth, err := s.repo.GetClicksByMonth(ctx, link.ID)
	if err != nil {
		return nil, err
	}

	byUA, err := s.repo.GetClicksByUserAgent(ctx, link.ID)
	if err != nil {
		return nil, err
	}

	return &domain.Analytics{
		ShortCode:   link.ShortCode,
		OriginalURL: link.OriginalURL,
		TotalClicks: totalClicks,
		Clicks:      clicks,
		ByDay:       byDay,
		ByMonth:     byMonth,
		ByUserAgent: byUA,
	}, nil
}

func (s *LinkService) cacheLink(ctx context.Context, link *domain.Link) {
	if s.cache == nil {
		return
	}
	if err := s.cache.Set(ctx, link); err != nil {
		s.logger.Warn("failed to cache link", "short_code", link.ShortCode, "error", err)
	}
}

func validateURL(rawURL string) error {
	if len(rawURL) == 0 || len(rawURL) > maxOriginalURLLen {
		return domain.ErrInvalidURL
	}

	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return domain.ErrInvalidURL
	}

	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" || isBlockedRedirectHost(host) {
		return domain.ErrInvalidURL
	}

	return nil
}

func isBlockedRedirectHost(host string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return true
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}

	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast()
}

func validateShortCode(code string) error {
	if len(code) > 32 {
		return domain.ErrShortCodeTooLong
	}
	if !shortCodeRegex.MatchString(code) {
		return domain.ErrShortCodeInvalid
	}
	return nil
}

func generateShortCode() (string, error) {
	b := make([]byte, shortCodeLength)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b), nil
}
