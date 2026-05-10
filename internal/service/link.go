package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/url"
	"regexp"
	"strings"

	"github.com/example/url-shortener-simple/internal/domain"
)

const (
	shortCodeLength     = 8
	maxGenerateAttempts = 5
	maxURLLength        = 4096
	alphabet            = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var shortCodeRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type LinkRepository interface {
	Create(ctx context.Context, link *domain.Link) error
	GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error)
}

type LinkCache interface {
	Get(ctx context.Context, shortCode string) (string, error)
	Set(ctx context.Context, shortCode string, originalURL string) error
}

type LinkService struct {
	repo  LinkRepository
	cache LinkCache
	log   *slog.Logger
}

func NewLinkService(repo LinkRepository, cache LinkCache, log *slog.Logger) *LinkService {
	if log == nil {
		log = slog.Default()
	}
	return &LinkService{repo: repo, cache: cache, log: log}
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
		return s.createAndCache(ctx, customCode, originalURL)
	}

	for attempt := 0; attempt < maxGenerateAttempts; attempt++ {
		shortCode, err := generateShortCode()
		if err != nil {
			return nil, err
		}

		link, err := s.createAndCache(ctx, shortCode, originalURL)
		if err == nil {
			return link, nil
		}
		if errors.Is(err, domain.ErrShortCodeExists) {
			continue
		}
		return nil, err
	}

	return nil, fmt.Errorf("%w after %d attempts", domain.ErrShortCodeExists, maxGenerateAttempts)
}

func (s *LinkService) Resolve(ctx context.Context, shortCode string) (string, error) {
	shortCode = strings.TrimSpace(shortCode)
	if err := validateShortCode(shortCode); err != nil {
		return "", err
	}

	if s.cache != nil {
		originalURL, err := s.cache.Get(ctx, shortCode)
		if err == nil && originalURL != "" {
			return originalURL, nil
		}
	}

	link, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}

	if s.cache != nil {
		if err := s.cache.Set(ctx, link.ShortCode, link.OriginalURL); err != nil {
			s.log.Warn("failed to cache link", "short_code", link.ShortCode, "error", err)
		}
	}

	return link.OriginalURL, nil
}

func (s *LinkService) createAndCache(ctx context.Context, shortCode, originalURL string) (*domain.Link, error) {
	link := &domain.Link{ShortCode: shortCode, OriginalURL: originalURL}
	if err := s.repo.Create(ctx, link); err != nil {
		return nil, err
	}

	if s.cache != nil {
		if err := s.cache.Set(ctx, link.ShortCode, link.OriginalURL); err != nil {
			s.log.Warn("failed to cache link", "short_code", link.ShortCode, "error", err)
		}
	}

	return link, nil
}

func validateURL(raw string) error {
	if raw == "" || len(raw) > maxURLLength {
		return domain.ErrInvalidURL
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return domain.ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return domain.ErrInvalidURL
	}
	return nil
}

func validateShortCode(code string) error {
	if code == "" || !shortCodeRegex.MatchString(code) {
		return domain.ErrShortCodeInvalid
	}
	if len(code) > 32 {
		return domain.ErrShortCodeTooLong
	}
	return nil
}

func generateShortCode() (string, error) {
	result := make([]byte, shortCodeLength)
	max := big.NewInt(int64(len(alphabet)))
	for i := range result {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate random code: %w", err)
		}
		result[i] = alphabet[n.Int64()]
	}
	return string(result), nil
}
