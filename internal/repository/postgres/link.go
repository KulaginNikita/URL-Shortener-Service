package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/example/url-shortener-simple/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LinkRepository struct {
	pool *pgxpool.Pool
}

func NewLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{pool: pool}
}

func (r *LinkRepository) Create(ctx context.Context, link *domain.Link) error {
	query := `
		INSERT INTO links (short_code, original_url)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := r.pool.QueryRow(ctx, query, link.ShortCode, link.OriginalURL).Scan(&link.ID, &link.CreatedAt)
	if err != nil {
		if isDuplicateKeyError(err) {
			return domain.ErrShortCodeExists
		}
		return fmt.Errorf("insert link: %w", err)
	}

	return nil
}

func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	query := `
		SELECT id, short_code, original_url, created_at
		FROM links
		WHERE short_code = $1
	`

	var link domain.Link
	err := r.pool.QueryRow(ctx, query, shortCode).Scan(&link.ID, &link.ShortCode, &link.OriginalURL, &link.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, fmt.Errorf("get link by short code: %w", err)
	}

	return &link, nil
}

func isDuplicateKeyError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
