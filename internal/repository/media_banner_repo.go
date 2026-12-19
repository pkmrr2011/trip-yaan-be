package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
)

type MediaBannerRepo struct {
	pool *pgxpool.Pool
}

func NewMediaBannerRepo(pool *pgxpool.Pool) *MediaBannerRepo {
	return &MediaBannerRepo{pool: pool}
}

func (r *MediaBannerRepo) CreateMedia(ctx context.Context, m *domain.MediaAsset) (*domain.MediaAsset, error) {
	tags := m.Tags
	if tags == nil {
		tags = []string{}
	}
	var out domain.MediaAsset
	err := r.pool.QueryRow(ctx, `
		INSERT INTO media_assets (name, kind, storage_key, public_url, mime_type, file_size_bytes, tags, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, name, kind, storage_key, public_url, mime_type, file_size_bytes, tags, uploaded_by, created_at
	`, m.Name, m.Kind, m.StorageKey, m.PublicURL, m.MimeType, m.FileSizeBytes, tags, m.UploadedBy).
		Scan(&out.ID, &out.Name, &out.Kind, &out.StorageKey, &out.PublicURL, &out.MimeType, &out.FileSizeBytes, &out.Tags, &out.UploadedBy, &out.CreatedAt)
	return &out, err
}

func (r *MediaBannerRepo) ListMedia(ctx context.Context, tag string, limit, offset int) ([]domain.MediaAsset, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, kind, storage_key, public_url, mime_type, file_size_bytes, tags, uploaded_by, created_at
		FROM media_assets
		WHERE ($1 = '' OR $1 = ANY(tags))
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, tag, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.MediaAsset, 0)
	for rows.Next() {
		var m domain.MediaAsset
		if err := rows.Scan(&m.ID, &m.Name, &m.Kind, &m.StorageKey, &m.PublicURL, &m.MimeType, &m.FileSizeBytes, &m.Tags, &m.UploadedBy, &m.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *MediaBannerRepo) DeleteMedia(ctx context.Context, id uuid.UUID) (*string, error) {
	var storageKey *string
	err := r.pool.QueryRow(ctx, `DELETE FROM media_assets WHERE id = $1 RETURNING storage_key`, id).Scan(&storageKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return storageKey, err
}

func (r *MediaBannerRepo) ListBanners(ctx context.Context, market string, activeOnly bool) ([]domain.Banner, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT b.id, b.placement, b.market, b.eyebrow, b.title, b.subtitle, b.cta_label, b.cta_href,
		       b.desktop_media_id, dm.public_url, b.mobile_media_id, mm.public_url,
		       b.sort_order, b.is_active, b.updated_at
		FROM banners b
		JOIN media_assets dm ON dm.id = b.desktop_media_id
		LEFT JOIN media_assets mm ON mm.id = b.mobile_media_id
		WHERE ($1 = '' OR b.market = $1 OR b.market = 'both')
		  AND ($2 = FALSE OR b.is_active = TRUE)
		ORDER BY b.placement, b.sort_order, b.updated_at DESC
	`, market, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Banner, 0)
	for rows.Next() {
		var b domain.Banner
		if err := rows.Scan(
			&b.ID, &b.Placement, &b.Market, &b.Eyebrow, &b.Title, &b.Subtitle, &b.CTALabel, &b.CTAHref,
			&b.DesktopMediaID, &b.DesktopImageURL, &b.MobileMediaID, &b.MobileImageURL,
			&b.SortOrder, &b.IsActive, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (r *MediaBannerRepo) GetBannerByID(ctx context.Context, id uuid.UUID) (*domain.Banner, error) {
	var b domain.Banner
	err := r.pool.QueryRow(ctx, `
		SELECT b.id, b.placement, b.market, b.eyebrow, b.title, b.subtitle, b.cta_label, b.cta_href,
		       b.desktop_media_id, dm.public_url, b.mobile_media_id, mm.public_url,
		       b.sort_order, b.is_active, b.updated_at
		FROM banners b
		JOIN media_assets dm ON dm.id = b.desktop_media_id
		LEFT JOIN media_assets mm ON mm.id = b.mobile_media_id
		WHERE b.id = $1
	`, id).Scan(
		&b.ID, &b.Placement, &b.Market, &b.Eyebrow, &b.Title, &b.Subtitle, &b.CTALabel, &b.CTAHref,
		&b.DesktopMediaID, &b.DesktopImageURL, &b.MobileMediaID, &b.MobileImageURL,
		&b.SortOrder, &b.IsActive, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &b, err
}

func (r *MediaBannerRepo) UpsertBanner(ctx context.Context, b *domain.Banner) (*domain.Banner, error) {
	var id uuid.UUID
	if b.ID == uuid.Nil {
		err := r.pool.QueryRow(ctx, `
			INSERT INTO banners (placement, market, eyebrow, title, subtitle, cta_label, cta_href, desktop_media_id, mobile_media_id, sort_order, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING id
		`, b.Placement, b.Market, b.Eyebrow, b.Title, b.Subtitle, b.CTALabel, b.CTAHref, b.DesktopMediaID, b.MobileMediaID, b.SortOrder, b.IsActive).Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		err := r.pool.QueryRow(ctx, `
			UPDATE banners
			SET placement=$2, market=$3, eyebrow=$4, title=$5, subtitle=$6, cta_label=$7, cta_href=$8,
			    desktop_media_id=$9, mobile_media_id=$10, sort_order=$11, is_active=$12
			WHERE id = $1
			RETURNING id
		`, b.ID, b.Placement, b.Market, b.Eyebrow, b.Title, b.Subtitle, b.CTALabel, b.CTAHref, b.DesktopMediaID, b.MobileMediaID, b.SortOrder, b.IsActive).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
	}
	return r.GetBannerByID(ctx, id)
}

func (r *MediaBannerRepo) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM banners WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
