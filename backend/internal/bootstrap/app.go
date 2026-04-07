package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"cloudflare-caching-purge/backend/internal/api/handler"
	"cloudflare-caching-purge/backend/internal/api/middleware"
	"cloudflare-caching-purge/backend/internal/api/router"
	"cloudflare-caching-purge/backend/internal/cloudflare"
	"cloudflare-caching-purge/backend/internal/config"
	"cloudflare-caching-purge/backend/internal/notification"
	"cloudflare-caching-purge/backend/internal/repository"
	"cloudflare-caching-purge/backend/internal/service"
)

type App struct {
	Config     config.Config
	Logger     *slog.Logger
	HTTPServer *http.Server
	DB         *sql.DB
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	db, err := repository.NewSQLite(ctx, cfg.SQLitePath)
	if err != nil {
		return nil, err
	}

	userRepo := repository.NewUserRepository(db)
	if err := userRepo.EnsureAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		return nil, err
	}
	configRepo := repository.NewPurgeConfigRepository(db)
	if err := configRepo.Seed(ctx, cfg.Zones); err != nil {
		return nil, err
	}

	authService := service.NewAuthService(cfg.JWTSecret, userRepo)
	domainService := service.NewDomainService(cfg.App.Name, configRepo)
	logRepo := repository.NewPurgeLogRepository(db)
	logService := service.NewLogService(logRepo, configRepo)
	configService := service.NewConfigService(configRepo, userRepo)

	var cfClient cloudflare.Client
	if cfg.MockCloudflare {
		cfClient = cloudflare.NewMockClient(cfg.MockCloudflareForceErr)
	} else {
		cfClient = cloudflare.NewHTTPClient(cfg.CloudflareAPIBaseURL, cfg.CloudflareAPIToken, cfg.HTTPTimeout)
	}
	larkNotifier := notification.NewLarkNotifier(cfg.Notification.Lark)
	purgeService := service.NewPurgeService(cfg.App.Name, configRepo, userRepo, cfClient, logRepo, larkNotifier, logger)

	httpHandler := router.New(
		authService,
		router.Handlers{
			Auth:   handler.NewAuthHandler(authService),
			Domain: handler.NewDomainHandler(domainService),
			Purge:  handler.NewPurgeHandler(purgeService),
			Log:    handler.NewLogHandler(logService),
			Config: handler.NewConfigHandler(configService),
			User:   handler.NewUserHandler(configService),
		},
		middleware.CORS,
		middleware.RequestID,
		middleware.Recover(logger),
		middleware.AccessLog(logger),
	)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           httpHandler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return &App{
		Config:     cfg,
		Logger:     logger,
		HTTPServer: server,
		DB:         db,
	}, nil
}

func (a *App) Shutdown(ctx context.Context) error {
	if a.DB != nil {
		if err := a.DB.Close(); err != nil {
			return fmt.Errorf("关闭数据库失败: %w", err)
		}
	}
	return a.HTTPServer.Shutdown(ctx)
}
