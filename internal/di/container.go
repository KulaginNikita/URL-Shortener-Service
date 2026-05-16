package di

import (
	"context"
	"fmt"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	wbfredis "github.com/wb-go/wbf/redis"
	"go.uber.org/zap"

	httpapi "github.com/KulaginNikita/url-shortener/internal/api/http"
	"github.com/KulaginNikita/url-shortener/internal/config"
	pgRepo "github.com/KulaginNikita/url-shortener/internal/repository/postgres"
	redisRepo "github.com/KulaginNikita/url-shortener/internal/repository/redis"
	"github.com/KulaginNikita/url-shortener/internal/service"
	"github.com/KulaginNikita/url-shortener/pkg/closer"
)

type Container struct {
	Config    *config.Config
	Logger    logger.Logger
	ZapLogger *zap.Logger
	Closer    *closer.Closer
	Postgres  *pgxdriver.Postgres
	Redis     *wbfredis.Client
	LinkRepo  *pgRepo.LinkRepository
	LinkCache *redisRepo.LinkCache
	LinkSvc   *service.LinkService
	Handler   *httpapi.Handler
	Router    *ginext.Engine
}

func NewContainer(ctx context.Context, cfg *config.Config, log logger.Logger, zapLog *zap.Logger) (*Container, error) {
	c := &Container{
		Config:    cfg,
		Logger:    log,
		ZapLogger: zapLog,
		Closer:    closer.New(zapLog),
	}

	if err := c.initPostgres(ctx); err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	c.initRedis()
	c.initRepositories()
	c.initServices()
	c.initHTTP()

	return c, nil
}

func (c *Container) initPostgres(_ context.Context) error {
	pg, err := pgxdriver.New(
		c.Config.Postgres.DSN,
		c.Logger,
		pgxdriver.MaxPoolSize(c.Config.Postgres.MaxPoolSize),
		pgxdriver.MaxConnAttempts(5),
	)
	if err != nil {
		return err
	}

	c.Postgres = pg
	c.Closer.Add("postgres", func(_ context.Context) error {
		pg.Close()
		return nil
	})

	return nil
}

func (c *Container) initRedis() {
	if c.Config.Redis.Address == "" {
		c.Logger.Info("redis not configured, caching disabled")
		return
	}

	client := wbfredis.New(c.Config.Redis.Address, c.Config.Redis.Password, c.Config.Redis.DB)
	c.Redis = client

	c.Closer.Add("redis", func(_ context.Context) error {
		return client.Close()
	})
}

func (c *Container) initRepositories() {
	c.LinkRepo = pgRepo.NewLinkRepository(c.Postgres)

	if c.Redis != nil {
		c.LinkCache = redisRepo.NewLinkCache(c.Redis, c.Config.Redis.TTL)
	}
}

func (c *Container) initServices() {
	var cache service.LinkCache
	if c.LinkCache != nil {
		cache = c.LinkCache
	}
	c.LinkSvc = service.NewLinkService(c.LinkRepo, cache, c.Logger)
}

func (c *Container) initHTTP() {
	c.Handler = httpapi.NewHandler(c.LinkSvc, c.Logger, c.Config.HTTP.BaseURL)
	c.Router = httpapi.NewRouter(c.Handler)
}
