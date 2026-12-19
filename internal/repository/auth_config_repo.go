package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
)

var ErrNotFound = domain.ErrNotFound

type AuthConfigRepo struct {
	pool *pgxpool.Pool
}

func NewAuthConfigRepo(pool *pgxpool.Pool) *AuthConfigRepo {
	return &AuthConfigRepo{pool: pool}
}

func (r *AuthConfigRepo) FindAdminByEmail(ctx context.Context, email string) (*domain.AdminUser, error) {
	var u domain.AdminUser
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM admin_users
		WHERE LOWER(email) = LOWER($1)
	`, email).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (r *AuthConfigRepo) FindAdminByID(ctx context.Context, id uuid.UUID) (*domain.AdminUser, error) {
	var u domain.AdminUser
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM admin_users
		WHERE id = $1
	`, id).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (r *AuthConfigRepo) UpsertAdminUser(ctx context.Context, email, name, passwordHash, role string) (*domain.AdminUser, error) {
	var u domain.AdminUser
	err := r.pool.QueryRow(ctx, `
		INSERT INTO admin_users (email, name, password_hash, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
		SET name = EXCLUDED.name, role = EXCLUDED.role
		RETURNING id, email, name, password_hash, role, is_active, created_at
	`, email, name, passwordHash, role).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	return &u, err
}

func (r *AuthConfigRepo) ListAdminUsers(ctx context.Context) ([]domain.AdminUser, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM admin_users
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.AdminUser, 0)
	for rows.Next() {
		var u domain.AdminUser
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *AuthConfigRepo) CreateAdminUser(ctx context.Context, email, name, passwordHash, role string) (*domain.AdminUser, error) {
	var u domain.AdminUser
	err := r.pool.QueryRow(ctx, `
		INSERT INTO admin_users (email, name, password_hash, role)
		VALUES (LOWER($1), $2, $3, $4)
		RETURNING id, email, name, password_hash, role, is_active, created_at
	`, email, name, passwordHash, role).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	return &u, err
}

func (r *AuthConfigRepo) UpdateAdminUser(ctx context.Context, id uuid.UUID, name, role string, isActive bool) (*domain.AdminUser, error) {
	var u domain.AdminUser
	err := r.pool.QueryRow(ctx, `
		UPDATE admin_users
		SET name = $2, role = $3, is_active = $4
		WHERE id = $1
		RETURNING id, email, name, password_hash, role, is_active, created_at
	`, id, name, role, isActive).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (r *AuthConfigRepo) GetConfig(ctx context.Context, key string) (*domain.SiteConfig, error) {
	var cfg domain.SiteConfig
	err := r.pool.QueryRow(ctx, `
		SELECT key, value, updated_by, updated_at
		FROM site_configs
		WHERE key = $1
	`, key).Scan(&cfg.Key, &cfg.Value, &cfg.UpdatedBy, &cfg.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &cfg, err
}

func (r *AuthConfigRepo) UpsertConfig(ctx context.Context, key string, value json.RawMessage, updatedBy *uuid.UUID) (*domain.SiteConfig, error) {
	var cfg domain.SiteConfig
	err := r.pool.QueryRow(ctx, `
		INSERT INTO site_configs (key, value, updated_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (key) DO UPDATE
		SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by
		RETURNING key, value, updated_by, updated_at
	`, key, value, updatedBy).Scan(&cfg.Key, &cfg.Value, &cfg.UpdatedBy, &cfg.UpdatedAt)
	return &cfg, err
}
