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

func defaultJSON(raw json.RawMessage, fallback string) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(fallback)
	}
	return raw
}

type CatalogRepo struct {
	pool *pgxpool.Pool
}

func NewCatalogRepo(pool *pgxpool.Pool) *CatalogRepo {
	return &CatalogRepo{pool: pool}
}

func (r *CatalogRepo) ListCategories(ctx context.Context, visibleOnly bool) ([]domain.Category, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.slug, c.name, c.title, c.description, c.media_id, m.public_url, c.is_visible, c.sort_order
		FROM categories c
		JOIN media_assets m ON m.id = c.media_id
		WHERE ($1 = FALSE OR c.is_visible = TRUE)
		ORDER BY c.sort_order, c.name
	`, visibleOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Category, 0)
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Title, &c.Description, &c.MediaID, &c.ImageURL, &c.IsVisible, &c.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CatalogRepo) GetCategoryByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	var c domain.Category
	err := r.pool.QueryRow(ctx, `
		SELECT c.id, c.slug, c.name, c.title, c.description, c.media_id, m.public_url, c.is_visible, c.sort_order
		FROM categories c
		JOIN media_assets m ON m.id = c.media_id
		WHERE c.id = $1
	`, id).Scan(&c.ID, &c.Slug, &c.Name, &c.Title, &c.Description, &c.MediaID, &c.ImageURL, &c.IsVisible, &c.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (r *CatalogRepo) UpsertCategory(ctx context.Context, c *domain.Category) (*domain.Category, error) {
	var id uuid.UUID
	if c.ID == uuid.Nil {
		err := r.pool.QueryRow(ctx, `
			INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, c.Slug, c.Name, c.Title, c.Description, c.MediaID, c.IsVisible, c.SortOrder).Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		err := r.pool.QueryRow(ctx, `
			UPDATE categories SET slug=$2, name=$3, title=$4, description=$5, media_id=$6, is_visible=$7, sort_order=$8
			WHERE id=$1 RETURNING id
		`, c.ID, c.Slug, c.Name, c.Title, c.Description, c.MediaID, c.IsVisible, c.SortOrder).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
	}
	return r.GetCategoryByID(ctx, id)
}

func (r *CatalogRepo) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *CatalogRepo) ListLocations(ctx context.Context, market string, visibleOnly bool) ([]domain.Location, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.slug, l.name, l.region, l.country, l.market, l.media_id, m.public_url, l.starting_price, l.tagline, l.is_visible, l.sort_order
		FROM locations l
		JOIN media_assets m ON m.id = l.media_id
		WHERE ($1 = '' OR l.market = $1)
		  AND ($2 = FALSE OR l.is_visible = TRUE)
		ORDER BY l.sort_order, l.name
	`, market, visibleOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Location, 0)
	for rows.Next() {
		var l domain.Location
		if err := rows.Scan(&l.ID, &l.Slug, &l.Name, &l.Region, &l.Country, &l.Market, &l.MediaID, &l.ImageURL, &l.StartingPrice, &l.Tagline, &l.IsVisible, &l.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *CatalogRepo) GetLocationByID(ctx context.Context, id uuid.UUID) (*domain.Location, error) {
	var l domain.Location
	err := r.pool.QueryRow(ctx, `
		SELECT l.id, l.slug, l.name, l.region, l.country, l.market, l.media_id, m.public_url, l.starting_price, l.tagline, l.is_visible, l.sort_order
		FROM locations l
		JOIN media_assets m ON m.id = l.media_id
		WHERE l.id = $1
	`, id).Scan(&l.ID, &l.Slug, &l.Name, &l.Region, &l.Country, &l.Market, &l.MediaID, &l.ImageURL, &l.StartingPrice, &l.Tagline, &l.IsVisible, &l.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &l, err
}

func (r *CatalogRepo) UpsertLocation(ctx context.Context, l *domain.Location) (*domain.Location, error) {
	var id uuid.UUID
	if l.ID == uuid.Nil {
		err := r.pool.QueryRow(ctx, `
			INSERT INTO locations (slug, name, region, country, market, media_id, starting_price, tagline, is_visible, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id
		`, l.Slug, l.Name, l.Region, l.Country, l.Market, l.MediaID, l.StartingPrice, l.Tagline, l.IsVisible, l.SortOrder).Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		err := r.pool.QueryRow(ctx, `
			UPDATE locations SET slug=$2, name=$3, region=$4, country=$5, market=$6, media_id=$7, starting_price=$8, tagline=$9, is_visible=$10, sort_order=$11
			WHERE id=$1 RETURNING id
		`, l.ID, l.Slug, l.Name, l.Region, l.Country, l.Market, l.MediaID, l.StartingPrice, l.Tagline, l.IsVisible, l.SortOrder).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
	}
	return r.GetLocationByID(ctx, id)
}

func (r *CatalogRepo) DeleteLocation(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM locations WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type PackageFilter struct {
	Status     string
	Market     string
	LocationID *uuid.UUID
	CategoryID *uuid.UUID
	TravelMode string
	Query      string
	Limit      int
	Offset     int
}

// ListPackages returns lightweight card fields (omitting heavy itinerary/highlights/route blobs).
func (r *CatalogRepo) ListPackages(ctx context.Context, f PackageFilter) ([]domain.Package, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.slug, p.trip_code, p.status, p.market, p.title, p.location_id, p.category_ids,
		       p.nights, p.days, p.stops, p.summary, p.cover_media_id, m.public_url,
		       p.rating, p.reviews_count, p.original_price, p.default_mode, p.modes, p.style_tags,
		       p.created_at, p.updated_at
		FROM packages p
		JOIN media_assets m ON m.id = p.cover_media_id
		WHERE ($1 = '' OR p.status = $1)
		  AND ($2 = '' OR p.market = $2)
		  AND ($3::uuid IS NULL OR p.location_id = $3)
		  AND ($4::uuid IS NULL OR $4 = ANY(p.category_ids))
		  AND ($5 = '' OR p.title ILIKE '%' || $5 || '%' OR p.summary ILIKE '%' || $5 || '%')
		  AND ($6 = '' OR p.default_mode = $6 OR EXISTS (
		        SELECT 1 FROM jsonb_array_elements(p.modes) AS mode_item
		        WHERE mode_item->>'mode' = $6 AND COALESCE((mode_item->>'available')::boolean, true) = true
		  ))
		ORDER BY p.updated_at DESC
		LIMIT $7 OFFSET $8
	`, f.Status, f.Market, f.LocationID, f.CategoryID, f.Query, f.TravelMode, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Package, 0)
	for rows.Next() {
		var p domain.Package
		if err := rows.Scan(
			&p.ID, &p.Slug, &p.TripCode, &p.Status, &p.Market, &p.Title, &p.LocationID, &p.CategoryIDs,
			&p.Nights, &p.Days, &p.Stops, &p.Summary, &p.CoverMediaID, &p.CoverImageURL,
			&p.Rating, &p.ReviewsCount, &p.OriginalPrice, &p.DefaultMode, &p.Modes, &p.StyleTags,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *CatalogRepo) GetPackageBySlug(ctx context.Context, slug string, publishedOnly bool) (*domain.Package, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT p.id, p.slug, p.trip_code, p.status, p.market, p.title, p.location_id, p.category_ids,
		       p.nights, p.days, p.stops, p.summary, p.cover_media_id, m.public_url, p.gallery,
		       p.rating, p.reviews_count, p.original_price, p.default_mode, p.modes, p.style_tags,
		       p.meta_notes, p.highlights, p.route, p.itinerary, p.included, p.excluded,
		       p.created_at, p.updated_at
		FROM packages p
		JOIN media_assets m ON m.id = p.cover_media_id
		WHERE p.slug = $1 AND ($2 = FALSE OR p.status = 'published')
	`, slug, publishedOnly)
	p, err := scanPackage(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *CatalogRepo) GetPackageByID(ctx context.Context, id uuid.UUID) (*domain.Package, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT p.id, p.slug, p.trip_code, p.status, p.market, p.title, p.location_id, p.category_ids,
		       p.nights, p.days, p.stops, p.summary, p.cover_media_id, m.public_url, p.gallery,
		       p.rating, p.reviews_count, p.original_price, p.default_mode, p.modes, p.style_tags,
		       p.meta_notes, p.highlights, p.route, p.itinerary, p.included, p.excluded,
		       p.created_at, p.updated_at
		FROM packages p
		JOIN media_assets m ON m.id = p.cover_media_id
		WHERE p.id = $1
	`, id)
	p, err := scanPackage(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *CatalogRepo) UpsertPackage(ctx context.Context, p *domain.Package) (*domain.Package, error) {
	if p.CategoryIDs == nil {
		p.CategoryIDs = []uuid.UUID{}
	}
	if p.StyleTags == nil {
		p.StyleTags = []string{}
	}
	if p.Excluded == nil {
		p.Excluded = []string{}
	}
	p.Gallery = defaultJSON(p.Gallery, `[]`)
	p.Modes = defaultJSON(p.Modes, `[]`)
	p.MetaNotes = defaultJSON(p.MetaNotes, `{}`)
	p.Highlights = defaultJSON(p.Highlights, `[]`)
	p.Route = defaultJSON(p.Route, `[]`)
	p.Itinerary = defaultJSON(p.Itinerary, `[]`)
	p.Included = defaultJSON(p.Included, `[]`)

	var id uuid.UUID
	if p.ID == uuid.Nil {
		err := r.pool.QueryRow(ctx, `
			INSERT INTO packages (
				slug, trip_code, status, market, title, location_id, category_ids,
				nights, days, stops, summary, cover_media_id, gallery, rating, reviews_count,
				original_price, default_mode, modes, style_tags, meta_notes, highlights,
				route, itinerary, included, excluded
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, $13, $14, $15,
				$16, $17, $18, $19, $20, $21,
				$22, $23, $24, $25
			) RETURNING id
		`, p.Slug, p.TripCode, p.Status, p.Market, p.Title, p.LocationID, p.CategoryIDs,
			p.Nights, p.Days, p.Stops, p.Summary, p.CoverMediaID, p.Gallery, p.Rating, p.ReviewsCount,
			p.OriginalPrice, p.DefaultMode, p.Modes, p.StyleTags, p.MetaNotes, p.Highlights,
			p.Route, p.Itinerary, p.Included, p.Excluded).Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		err := r.pool.QueryRow(ctx, `
			UPDATE packages SET
				slug=$2, trip_code=$3, status=$4, market=$5, title=$6, location_id=$7, category_ids=$8,
				nights=$9, days=$10, stops=$11, summary=$12, cover_media_id=$13, gallery=$14, rating=$15, reviews_count=$16,
				original_price=$17, default_mode=$18, modes=$19, style_tags=$20, meta_notes=$21, highlights=$22,
				route=$23, itinerary=$24, included=$25, excluded=$26
			WHERE id=$1 RETURNING id
		`, p.ID, p.Slug, p.TripCode, p.Status, p.Market, p.Title, p.LocationID, p.CategoryIDs,
			p.Nights, p.Days, p.Stops, p.Summary, p.CoverMediaID, p.Gallery, p.Rating, p.ReviewsCount,
			p.OriginalPrice, p.DefaultMode, p.Modes, p.StyleTags, p.MetaNotes, p.Highlights,
			p.Route, p.Itinerary, p.Included, p.Excluded).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
	}
	return r.GetPackageByID(ctx, id)
}

func (r *CatalogRepo) DeletePackage(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM packages WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *CatalogRepo) ListBundles(ctx context.Context, status, placement string) ([]domain.Bundle, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT b.id, b.slug, b.status, b.name, b.tagline, b.description, b.cover_media_id, m.public_url,
		       b.package_ids, b.add_ons, b.discount_type, b.discount_value, b.homepage_placement,
		       b.show_in_offers, b.created_at, b.updated_at
		FROM bundles b
		JOIN media_assets m ON m.id = b.cover_media_id
		WHERE ($1 = '' OR b.status = $1)
		  AND ($2 = '' OR b.homepage_placement = $2 OR b.homepage_placement = 'both')
		ORDER BY b.updated_at DESC
	`, status, placement)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Bundle, 0)
	for rows.Next() {
		var b domain.Bundle
		if err := rows.Scan(
			&b.ID, &b.Slug, &b.Status, &b.Name, &b.Tagline, &b.Description, &b.CoverMediaID, &b.CoverImageURL,
			&b.PackageIDs, &b.AddOns, &b.DiscountType, &b.DiscountValue, &b.HomepagePlacement,
			&b.ShowInOffers, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *CatalogRepo) GetBundleByID(ctx context.Context, id uuid.UUID) (*domain.Bundle, error) {
	var b domain.Bundle
	err := r.pool.QueryRow(ctx, `
		SELECT b.id, b.slug, b.status, b.name, b.tagline, b.description, b.cover_media_id, m.public_url,
		       b.package_ids, b.add_ons, b.discount_type, b.discount_value, b.homepage_placement,
		       b.show_in_offers, b.created_at, b.updated_at
		FROM bundles b
		JOIN media_assets m ON m.id = b.cover_media_id
		WHERE b.id = $1
	`, id).Scan(
		&b.ID, &b.Slug, &b.Status, &b.Name, &b.Tagline, &b.Description, &b.CoverMediaID, &b.CoverImageURL,
		&b.PackageIDs, &b.AddOns, &b.DiscountType, &b.DiscountValue, &b.HomepagePlacement,
		&b.ShowInOffers, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &b, err
}

func (r *CatalogRepo) GetBundleBySlug(ctx context.Context, slug string) (*domain.Bundle, error) {
	var b domain.Bundle
	err := r.pool.QueryRow(ctx, `
		SELECT b.id, b.slug, b.status, b.name, b.tagline, b.description, b.cover_media_id, m.public_url,
		       b.package_ids, b.add_ons, b.discount_type, b.discount_value, b.homepage_placement,
		       b.show_in_offers, b.created_at, b.updated_at
		FROM bundles b
		JOIN media_assets m ON m.id = b.cover_media_id
		WHERE b.slug = $1 AND b.status = 'published'
	`, slug).Scan(
		&b.ID, &b.Slug, &b.Status, &b.Name, &b.Tagline, &b.Description, &b.CoverMediaID, &b.CoverImageURL,
		&b.PackageIDs, &b.AddOns, &b.DiscountType, &b.DiscountValue, &b.HomepagePlacement,
		&b.ShowInOffers, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &b, err
}

func (r *CatalogRepo) UpsertBundle(ctx context.Context, b *domain.Bundle) (*domain.Bundle, error) {
	if b.PackageIDs == nil {
		b.PackageIDs = []uuid.UUID{}
	}
	b.AddOns = defaultJSON(b.AddOns, `[]`)

	var id uuid.UUID
	if b.ID == uuid.Nil {
		err := r.pool.QueryRow(ctx, `
			INSERT INTO bundles (slug, status, name, tagline, description, cover_media_id, package_ids, add_ons, discount_type, discount_value, homepage_placement, show_in_offers)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id
		`, b.Slug, b.Status, b.Name, b.Tagline, b.Description, b.CoverMediaID, b.PackageIDs, b.AddOns, b.DiscountType, b.DiscountValue, b.HomepagePlacement, b.ShowInOffers).Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		err := r.pool.QueryRow(ctx, `
			UPDATE bundles SET slug=$2, status=$3, name=$4, tagline=$5, description=$6, cover_media_id=$7, package_ids=$8, add_ons=$9, discount_type=$10, discount_value=$11, homepage_placement=$12, show_in_offers=$13
			WHERE id=$1 RETURNING id
		`, b.ID, b.Slug, b.Status, b.Name, b.Tagline, b.Description, b.CoverMediaID, b.PackageIDs, b.AddOns, b.DiscountType, b.DiscountValue, b.HomepagePlacement, b.ShowInOffers).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
	}
	return r.GetBundleByID(ctx, id)
}

func (r *CatalogRepo) DeleteBundle(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM bundles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPackage(row rowScanner) (*domain.Package, error) {
	var p domain.Package
	err := row.Scan(
		&p.ID, &p.Slug, &p.TripCode, &p.Status, &p.Market, &p.Title, &p.LocationID, &p.CategoryIDs,
		&p.Nights, &p.Days, &p.Stops, &p.Summary, &p.CoverMediaID, &p.CoverImageURL, &p.Gallery,
		&p.Rating, &p.ReviewsCount, &p.OriginalPrice, &p.DefaultMode, &p.Modes, &p.StyleTags,
		&p.MetaNotes, &p.Highlights, &p.Route, &p.Itinerary, &p.Included, &p.Excluded,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
