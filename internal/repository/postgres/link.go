package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/KulaginNikita/url-shortener/internal/domain"
)

type LinkRepository struct {
	pg *pgxdriver.Postgres
}

func NewLinkRepository(pg *pgxdriver.Postgres) *LinkRepository {
	return &LinkRepository{pg: pg}
}

func (r *LinkRepository) Create(ctx context.Context, link *domain.Link) error {
	sql, args, err := r.pg.Insert("links").
		Columns("short_code", "original_url").
		Values(link.ShortCode, link.OriginalURL).
		Suffix("RETURNING id, created_at").
		ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	err = r.pg.QueryRow(ctx, sql, args...).Scan(&link.ID, &link.CreatedAt)
	if err != nil {
		if isDuplicateKeyError(err) {
			return domain.ErrShortCodeExists
		}
		return fmt.Errorf("insert link: %w", err)
	}
	return nil
}

func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	sql, args, err := r.pg.Select("id", "short_code", "original_url", "created_at").
		From("links").
		Where(squirrel.Eq{"short_code": shortCode}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	var link domain.Link
	err = r.pg.QueryRow(ctx, sql, args...).Scan(&link.ID, &link.ShortCode, &link.OriginalURL, &link.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, fmt.Errorf("get link: %w", err)
	}
	return &link, nil
}

func (r *LinkRepository) SaveClick(ctx context.Context, click *domain.Click) error {
	sql, args, err := r.pg.Insert("clicks").
		Columns("link_id", "user_agent", "ip").
		Values(click.LinkID, click.UserAgent, click.IP).
		Suffix("RETURNING id, created_at").
		ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	err = r.pg.QueryRow(ctx, sql, args...).Scan(&click.ID, &click.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert click: %w", err)
	}
	return nil
}

func (r *LinkRepository) GetClicks(ctx context.Context, linkID int64) ([]domain.ClickInfo, error) {
	sql, args, err := r.pg.Select("user_agent", "ip", "created_at").
		From("clicks").
		Where(squirrel.Eq{"link_id": linkID}).
		OrderBy("created_at DESC").
		Limit(1000).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pg.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query clicks: %w", err)
	}
	defer rows.Close()

	var clicks []domain.ClickInfo
	for rows.Next() {
		var c domain.ClickInfo
		if err := rows.Scan(&c.UserAgent, &c.IP, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan click: %w", err)
		}
		clicks = append(clicks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clicks: %w", err)
	}
	return clicks, nil
}

func (r *LinkRepository) GetClicksByDay(ctx context.Context, linkID int64) ([]domain.DayStat, error) {
	sql, args, err := r.pg.Select(
		"TO_CHAR(created_at, 'YYYY-MM-DD') AS date",
		"COUNT(*) AS count",
	).
		From("clicks").
		Where(squirrel.Eq{"link_id": linkID}).
		GroupBy("date").
		OrderBy("date DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pg.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query by day: %w", err)
	}
	defer rows.Close()

	var stats []domain.DayStat
	for rows.Next() {
		var s domain.DayStat
		if err := rows.Scan(&s.Date, &s.Count); err != nil {
			return nil, fmt.Errorf("scan day stat: %w", err)
		}
		stats = append(stats, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate day stats: %w", err)
	}
	return stats, nil
}

func (r *LinkRepository) GetClicksByMonth(ctx context.Context, linkID int64) ([]domain.MonthStat, error) {
	sql, args, err := r.pg.Select(
		"TO_CHAR(created_at, 'YYYY-MM') AS month",
		"COUNT(*) AS count",
	).
		From("clicks").
		Where(squirrel.Eq{"link_id": linkID}).
		GroupBy("month").
		OrderBy("month DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pg.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query by month: %w", err)
	}
	defer rows.Close()

	var stats []domain.MonthStat
	for rows.Next() {
		var s domain.MonthStat
		if err := rows.Scan(&s.Month, &s.Count); err != nil {
			return nil, fmt.Errorf("scan month stat: %w", err)
		}
		stats = append(stats, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate month stats: %w", err)
	}
	return stats, nil
}

func (r *LinkRepository) GetClicksByUserAgent(ctx context.Context, linkID int64) ([]domain.UserAgentStat, error) {
	sql, args, err := r.pg.Select("user_agent", "COUNT(*) AS count").
		From("clicks").
		Where(squirrel.Eq{"link_id": linkID}).
		GroupBy("user_agent").
		OrderBy("count DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pg.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query by user agent: %w", err)
	}
	defer rows.Close()

	var stats []domain.UserAgentStat
	for rows.Next() {
		var s domain.UserAgentStat
		if err := rows.Scan(&s.UserAgent, &s.Count); err != nil {
			return nil, fmt.Errorf("scan user agent stat: %w", err)
		}
		stats = append(stats, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user agent stats: %w", err)
	}
	return stats, nil
}

func (r *LinkRepository) CountClicks(ctx context.Context, linkID int64) (int, error) {
	sql, args, err := r.pg.Select("COUNT(*)").
		From("clicks").
		Where(squirrel.Eq{"link_id": linkID}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build query: %w", err)
	}

	var count int
	err = r.pg.QueryRow(ctx, sql, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count clicks: %w", err)
	}
	return count, nil
}

func isDuplicateKeyError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
