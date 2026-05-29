package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/url-shortener/internal/config"
	"github.com/KulaginNikita/url-shortener/internal/di"
	pkglogger "github.com/KulaginNikita/url-shortener/pkg/logger"
)

func Run(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	zapLog, err := pkglogger.New(cfg.Logger)
	if err != nil {
		return fmt.Errorf("init zap logger: %w", err)
	}
	defer zapLog.Sync()

	log, err := logger.InitLogger(logger.ZapEngine, cfg.App.Name, cfg.App.Env, logger.WithLevel(logger.InfoLevel))
	if err != nil {
		return fmt.Errorf("init wbf logger: %w", err)
	}

	ctx := context.Background()
	container, err := di.NewContainer(ctx, cfg, log, zapLog)
	if err != nil {
		return fmt.Errorf("init di container: %w", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.HTTP.Port,
		Handler:           container.Router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	container.Closer.Add("http-server", func(ctx context.Context) error {
		shutdownCtx, cancel := context.WithTimeout(ctx, cfg.HTTP.ShutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})

	go func() {
		log.Info("starting HTTP server", "port", cfg.HTTP.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("HTTP server error", "error", err)
		}
	}()

	return container.Closer.WaitAndClose(cfg.HTTP.ShutdownTimeout)
}
