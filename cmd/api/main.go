package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
	"github.com/pkmrr2011/tripyaan-backend/internal/config"
	"github.com/pkmrr2011/tripyaan-backend/internal/db"
	"github.com/pkmrr2011/tripyaan-backend/internal/handler"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
	"github.com/pkmrr2011/tripyaan-backend/internal/storage"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	log.Info("postgres connected and migrations applied")

	redisCache, err := cache.NewRedis(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Error("failed to connect redis", "error", err)
		os.Exit(1)
	}
	defer func() { _ = redisCache.Close() }()
	log.Info("redis connected")

	s3Svc, err := storage.NewS3(ctx, cfg)
	if err != nil {
		log.Error("failed to initialize s3", "error", err)
		os.Exit(1)
	}
	if s3Svc == nil {
		log.Warn("S3_BUCKET not set; presigned upload endpoint will return configuration error until set")
	}

	jwtMgr := auth.NewJWTManager(cfg.JWTAccessSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)

	authCfgRepo := repository.NewAuthConfigRepo(pool)
	mediaRepo := repository.NewMediaBannerRepo(pool)
	catalogRepo := repository.NewCatalogRepo(pool)
	crmRepo := repository.NewCRMRepo(pool)

	catSvc := service.NewCatalogService(catalogRepo, mediaRepo, authCfgRepo, redisCache, s3Svc)
	crmSvc := service.NewCRMService(crmRepo, catalogRepo)

	handlers := handler.Handlers{
		Public:        handler.NewPublicHandler(pool, redisCache, catalogRepo, crmRepo, catSvc, crmSvc),
		Auth:          handler.NewAuthHandler(authCfgRepo, jwtMgr, redisCache, cfg),
		User:          handler.NewUserHandler(authCfgRepo),
		Media:         handler.NewMediaHandler(mediaRepo, catSvc),
		Banner:        handler.NewBannerHandler(mediaRepo, catSvc),
		Category:      handler.NewCategoryHandler(catalogRepo, catSvc),
		Location:      handler.NewLocationHandler(catalogRepo, catSvc),
		Package:       handler.NewPackageHandler(catalogRepo, catSvc),
		Bundle:        handler.NewBundleHandler(catalogRepo, catSvc),
		Config:        handler.NewConfigHandler(authCfgRepo, catSvc),
		Lead:          handler.NewLeadHandler(crmRepo, crmSvc),
		CustomPackage: handler.NewCustomPackageHandler(crmRepo, crmSvc),
		Booking:       handler.NewBookingHandler(crmRepo, crmSvc),
		FollowUp:      handler.NewFollowUpHandler(crmRepo),
		Metrics:       handler.NewMetricsHandler(pool, redisCache),
	}

	router := handler.NewRouter(cfg, log, redisCache, jwtMgr, handlers)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("tripyaan api listening", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown error", "error", err)
	}
	log.Info("server stopped")
}
