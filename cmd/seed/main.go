package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/config"
	"github.com/pkmrr2011/tripyaan-backend/internal/db"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		log.Error("config error", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres error", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Error("migrate error", "error", err)
		os.Exit(1)
	}

	repo := repository.NewAuthConfigRepo(pool)

	email := envOr("SEED_ADMIN_EMAIL", "admin@tripyaan.com")
	password := envOr("SEED_ADMIN_PASSWORD", "ChangeMe123!")
	name := envOr("SEED_ADMIN_NAME", "Aman (Super Admin)")

	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Error("hash error", "error", err)
		os.Exit(1)
	}

	adminUser, err := repo.UpsertAdminUser(ctx, email, name, hash, "admin")
	if err != nil {
		log.Error("seed admin error", "error", err)
		os.Exit(1)
	}
	log.Info("seeded super admin", "email", adminUser.Email, "role", adminUser.Role)

	defaultSettings, _ := json.Marshal(map[string]string{
		"phone":         "+91 98765 43210",
		"whatsapp":      "+91 98765 43210",
		"email":         "hello@tripyaan.com",
		"footerTagline": "Thoughtfully crafted domestic & international journeys.",
	})
	if _, err := repo.UpsertConfig(ctx, "settings", defaultSettings, &adminUser.ID); err != nil {
		log.Error("seed settings error", "error", err)
		os.Exit(1)
	}
	log.Info("seeded default site_configs")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
