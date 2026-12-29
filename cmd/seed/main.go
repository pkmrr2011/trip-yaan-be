package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"log/slog"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/config"
	"github.com/pkmrr2011/tripyaan-backend/internal/db"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

//go:embed catalog_seed.json
var catalogSeedJSON []byte

type seedPayload struct {
	Settings   json.RawMessage `json:"settings"`
	Wizard     json.RawMessage `json:"wizard"`
	Categories []seedCategory  `json:"categories"`
	Locations  []seedLocation  `json:"locations"`
	Packages   []seedPackage   `json:"packages"`
	Bundles    []seedBundle    `json:"bundles"`
	Media      []seedMedia     `json:"media"`
	Homepage   struct {
		National      seedHomepage `json:"national"`
		International seedHomepage `json:"international"`
	} `json:"homepage"`
}

type seedMedia struct {
	Name string   `json:"name"`
	Src  string   `json:"src"`
	Tags []string `json:"tags"`
}

type seedCategory struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	IsVisible   bool   `json:"isVisible"`
}

type seedLocation struct {
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Region        string `json:"region"`
	Country       string `json:"country"`
	Type          string `json:"type"`
	Image         string `json:"image"`
	StartingPrice int    `json:"startingPrice"`
	Tagline       string `json:"tagline"`
}

type seedPackage struct {
	Slug             string          `json:"slug"`
	Status           string          `json:"status"`
	Market           string          `json:"market"`
	Title            string          `json:"title"`
	LocationName     string          `json:"locationName"`
	Category         string          `json:"category"`
	Nights           int16           `json:"nights"`
	Days             int16           `json:"days"`
	Stops            string          `json:"stops"`
	Summary          string          `json:"summary"`
	Image            string          `json:"image"`
	Gallery          json.RawMessage `json:"gallery"`
	Rating           float64         `json:"rating"`
	Reviews          int             `json:"reviews"`
	OriginalPrice    int             `json:"originalPrice"`
	Modes            json.RawMessage `json:"modes"`
	DefaultMode      string          `json:"defaultMode"`
	Style            []string        `json:"style"`
	BestTime         string          `json:"bestTime"`
	BestTimeNote     string          `json:"bestTimeNote"`
	HighestPoint     string          `json:"highestPoint"`
	HighestPointNote string          `json:"highestPointNote"`
	TripID           string          `json:"tripId"`
	DrivingNote      string          `json:"drivingNote"`
	VehicleNote      string          `json:"vehicleNote"`
	Highlights       json.RawMessage `json:"highlights"`
	Route            json.RawMessage `json:"route"`
	Itinerary        json.RawMessage `json:"itinerary"`
	Included         json.RawMessage `json:"included"`
	Excluded         []string        `json:"excluded"`
}

type seedBundle struct {
	Slug              string          `json:"slug"`
	Status            string          `json:"status"`
	Name              string          `json:"name"`
	Tagline           string          `json:"tagline"`
	Description       string          `json:"description"`
	Image             string          `json:"image"`
	PackageSlugs      []string        `json:"packageSlugs"`
	AddOns            json.RawMessage `json:"addOns"`
	DiscountType      string          `json:"discountType"`
	DiscountValue     int             `json:"discountValue"`
	HomepagePlacement string          `json:"homepagePlacement"`
	ShowInOffers      bool            `json:"showInOffers"`
}

type seedHomepage struct {
	Hero struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Image       string `json:"image"`
	} `json:"hero"`
	BuildTrip struct {
		Eyebrow string `json:"eyebrow"`
		Heading string `json:"heading"`
		Body    string `json:"body"`
		Image   string `json:"image"`
	} `json:"buildTrip"`
	Why struct {
		Eyebrow string `json:"eyebrow"`
		Heading string `json:"heading"`
		Image   string `json:"image"`
	} `json:"why"`
	Spotlight struct {
		Eyebrow  string `json:"eyebrow"`
		Headline string `json:"headline"`
		Body     string `json:"body"`
		Image    string `json:"image"`
		CTALabel string `json:"ctaLabel"`
		CTAHref  string `json:"ctaHref"`
	} `json:"spotlight"`
}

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

	var data seedPayload
	if err := json.Unmarshal(catalogSeedJSON, &data); err != nil {
		log.Error("unmarshal catalog_seed.json error", "error", err)
		os.Exit(1)
	}

	mediaByURL := make(map[string]uuid.UUID)
	for _, m := range data.Media {
		if m.Src == "" {
			continue
		}
		if _, exists := mediaByURL[m.Src]; exists {
			continue
		}
		id, err := ensureMedia(ctx, pool, m.Name, m.Src, m.Tags, adminUser.ID)
		if err != nil {
			log.Error("seed media error", "url", m.Src, "error", err)
			os.Exit(1)
		}
		mediaByURL[m.Src] = id
	}
	getMediaID := func(label, url string) uuid.UUID {
		if id, ok := mediaByURL[url]; ok {
			return id
		}
		id, err := ensureMedia(ctx, pool, label, url, []string{"seed"}, adminUser.ID)
		if err != nil {
			log.Error("ensure media error", "url", url, "error", err)
			os.Exit(1)
		}
		mediaByURL[url] = id
		return id
	}

	// Categories
	catByName := make(map[string]uuid.UUID)
	for i, c := range data.Categories {
		slug := slugify(c.Name)
		mediaID := getMediaID(c.Name, c.Image)
		var id uuid.UUID
		err := pool.QueryRow(ctx, `
			INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (slug) DO UPDATE
			SET name = EXCLUDED.name, title = EXCLUDED.title, description = EXCLUDED.description,
			    media_id = EXCLUDED.media_id, is_visible = EXCLUDED.is_visible, sort_order = EXCLUDED.sort_order
			RETURNING id
		`, slug, c.Name, c.Title, c.Description, mediaID, c.IsVisible, i+1).Scan(&id)
		if err != nil {
			log.Error("seed category error", "name", c.Name, "error", err)
			os.Exit(1)
		}
		catByName[strings.ToLower(c.Name)] = id
	}

	// Locations
	locByName := make(map[string]uuid.UUID)
	for i, l := range data.Locations {
		mediaID := getMediaID(l.Name, l.Image)
		market := l.Type
		if market != "international" {
			market = "domestic"
		}
		var id uuid.UUID
		err := pool.QueryRow(ctx, `
			INSERT INTO locations (slug, name, region, country, market, media_id, starting_price, tagline, is_visible, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, TRUE, $9)
			ON CONFLICT (slug) DO UPDATE
			SET name = EXCLUDED.name, region = EXCLUDED.region, country = EXCLUDED.country,
			    market = EXCLUDED.market, media_id = EXCLUDED.media_id, starting_price = EXCLUDED.starting_price,
			    tagline = EXCLUDED.tagline, sort_order = EXCLUDED.sort_order
			RETURNING id
		`, l.Slug, l.Name, l.Region, l.Country, market, mediaID, l.StartingPrice, l.Tagline, i+1).Scan(&id)
		if err != nil {
			log.Error("seed location error", "slug", l.Slug, "error", err)
			os.Exit(1)
		}
		locByName[strings.ToLower(l.Name)] = id
	}

	// Packages
	pkgBySlug := make(map[string]uuid.UUID)
	for _, p := range data.Packages {
		coverID := getMediaID(p.Title, p.Image)
		var locID *uuid.UUID
		if id, ok := locByName[strings.ToLower(p.LocationName)]; ok {
			locID = &id
		}
		catIDs := []uuid.UUID{}
		if cid, ok := catByName[strings.ToLower(p.Category)]; ok {
			catIDs = append(catIDs, cid)
		}
		tripCode := p.TripID
		if tripCode == "" {
			tripCode = "TY-" + strings.ToUpper(p.Slug[:min(6, len(p.Slug))])
		}
		metaNotes, _ := json.Marshal(map[string]string{
			"bestTime":         p.BestTime,
			"bestTimeNote":     p.BestTimeNote,
			"highestPoint":     p.HighestPoint,
			"highestPointNote": p.HighestPointNote,
			"tripId":           tripCode,
			"drivingNote":      p.DrivingNote,
			"vehicleNote":      p.VehicleNote,
		})
		styleTags := p.Style
		if styleTags == nil {
			styleTags = []string{}
		}
		excluded := p.Excluded
		if excluded == nil {
			excluded = []string{}
		}
		defaultMode := p.DefaultMode
		if defaultMode == "" {
			defaultMode = "Flight"
		}
		status := p.Status
		if status == "" {
			status = "published"
		}
		market := p.Market
		if market != "international" {
			market = "domestic"
		}

		var id uuid.UUID
		err := pool.QueryRow(ctx, `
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
			)
			ON CONFLICT (slug) DO UPDATE SET
				trip_code = EXCLUDED.trip_code, status = EXCLUDED.status, market = EXCLUDED.market,
				title = EXCLUDED.title, location_id = EXCLUDED.location_id, category_ids = EXCLUDED.category_ids,
				nights = EXCLUDED.nights, days = EXCLUDED.days, stops = EXCLUDED.stops, summary = EXCLUDED.summary,
				cover_media_id = EXCLUDED.cover_media_id, gallery = EXCLUDED.gallery, rating = EXCLUDED.rating,
				reviews_count = EXCLUDED.reviews_count, original_price = EXCLUDED.original_price,
				default_mode = EXCLUDED.default_mode, modes = EXCLUDED.modes, style_tags = EXCLUDED.style_tags,
				meta_notes = EXCLUDED.meta_notes, highlights = EXCLUDED.highlights, route = EXCLUDED.route,
				itinerary = EXCLUDED.itinerary, included = EXCLUDED.included, excluded = EXCLUDED.excluded
			RETURNING id
		`, p.Slug, tripCode, status, market, p.Title, locID, catIDs,
			p.Nights, p.Days, p.Stops, p.Summary, coverID, fallbackJSON(p.Gallery, `[]`), p.Rating, p.Reviews,
			p.OriginalPrice, defaultMode, fallbackJSON(p.Modes, `[]`), styleTags, metaNotes, fallbackJSON(p.Highlights, `[]`),
			fallbackJSON(p.Route, `[]`), fallbackJSON(p.Itinerary, `[]`), fallbackJSON(p.Included, `[]`), excluded).Scan(&id)
		if err != nil {
			log.Error("seed package error", "slug", p.Slug, "error", err)
			os.Exit(1)
		}
		pkgBySlug[p.Slug] = id
	}

	// Bundles
	for _, b := range data.Bundles {
		coverID := getMediaID(b.Name, b.Image)
		pkgIDs := make([]uuid.UUID, 0, len(b.PackageSlugs))
		for _, s := range b.PackageSlugs {
			if pid, ok := pkgBySlug[s]; ok {
				pkgIDs = append(pkgIDs, pid)
			}
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO bundles (
				slug, status, name, tagline, description, cover_media_id, package_ids,
				add_ons, discount_type, discount_value, homepage_placement, show_in_offers
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			ON CONFLICT (slug) DO UPDATE SET
				status = EXCLUDED.status, name = EXCLUDED.name, tagline = EXCLUDED.tagline,
				description = EXCLUDED.description, cover_media_id = EXCLUDED.cover_media_id,
				package_ids = EXCLUDED.package_ids, add_ons = EXCLUDED.add_ons,
				discount_type = EXCLUDED.discount_type, discount_value = EXCLUDED.discount_value,
				homepage_placement = EXCLUDED.homepage_placement, show_in_offers = EXCLUDED.show_in_offers
		`, b.Slug, b.Status, b.Name, b.Tagline, b.Description, coverID, pkgIDs,
			fallbackJSON(b.AddOns, `[]`), b.DiscountType, b.DiscountValue, b.HomepagePlacement, b.ShowInOffers); err != nil {
			log.Error("seed bundle error", "slug", b.Slug, "error", err)
			os.Exit(1)
		}
	}

	// Banners (seed once when banners table is empty)
	var bannerCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM banners`).Scan(&bannerCount); err != nil {
		log.Error("count banners error", "error", err)
		os.Exit(1)
	}
	if bannerCount == 0 {
		seedMarketBanners(ctx, pool, log, "national", data.Homepage.National, getMediaID)
		seedMarketBanners(ctx, pool, log, "international", data.Homepage.International, getMediaID)
	}

	// Site Configs
	natRaw, _ := json.Marshal(data.Homepage.National)
	_ = natRaw
	// Re-read raw homepage sections from catalogSeedJSON so full fields (destinations, feelings, stories, journal, etc.) are preserved
	var rawMap map[string]json.RawMessage
	_ = json.Unmarshal(catalogSeedJSON, &rawMap)
	var hpMap map[string]json.RawMessage
	_ = json.Unmarshal(rawMap["homepage"], &hpMap)

	configs := map[string]json.RawMessage{
		"settings":               data.Settings,
		"wizard":                 data.Wizard,
		"homepage_national":      hpMap["national"],
		"homepage_international": hpMap["international"],
	}
	for k, v := range configs {
		if len(v) == 0 {
			continue
		}
		if _, err := repo.UpsertConfig(ctx, k, v, &adminUser.ID); err != nil {
			log.Error("seed config error", "key", k, "error", err)
			os.Exit(1)
		}
	}

	log.Info("seeded full catalog and site_configs",
		"media", len(mediaByURL),
		"categories", len(data.Categories),
		"locations", len(data.Locations),
		"packages", len(data.Packages),
		"bundles", len(data.Bundles),
	)
}

func seedMarketBanners(
	ctx context.Context,
	pool *pgxpool.Pool,
	log *slog.Logger,
	market string,
	hp seedHomepage,
	getMediaID func(label, url string) uuid.UUID,
) {
	items := []struct {
		placement string
		eyebrow   string
		title     string
		subtitle  string
		ctaLabel  string
		ctaHref   string
		image     string
	}{
		{"hero", "", hp.Hero.Title, hp.Hero.Description, "", "", hp.Hero.Image},
		{"spotlight", hp.Spotlight.Eyebrow, hp.Spotlight.Headline, hp.Spotlight.Body, hp.Spotlight.CTALabel, hp.Spotlight.CTAHref, hp.Spotlight.Image},
		{"build_trip", hp.BuildTrip.Eyebrow, hp.BuildTrip.Heading, hp.BuildTrip.Body, "", "", hp.BuildTrip.Image},
		{"why_us", hp.Why.Eyebrow, hp.Why.Heading, "", "", "", hp.Why.Image},
	}
	for idx, it := range items {
		if it.image == "" || it.title == "" {
			continue
		}
		mediaID := getMediaID(market+"-"+it.placement, it.image)
		if _, err := pool.Exec(ctx, `
			INSERT INTO banners (placement, market, eyebrow, title, subtitle, cta_label, cta_href, desktop_media_id, sort_order, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE)
		`, it.placement, market, it.eyebrow, it.title, it.subtitle, it.ctaLabel, it.ctaHref, mediaID, idx+1); err != nil {
			log.Error("seed banner error", "market", market, "placement", it.placement, "error", err)
			os.Exit(1)
		}
	}
}

func ensureMedia(ctx context.Context, pool *pgxpool.Pool, name, url string, tags []string, uploadedBy uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := pool.QueryRow(ctx, `SELECT id FROM media_assets WHERE public_url = $1 LIMIT 1`, url).Scan(&id)
	if err == nil {
		return id, nil
	}
	if tags == nil {
		tags = []string{}
	}
	err = pool.QueryRow(ctx, `
		INSERT INTO media_assets (name, kind, public_url, tags, uploaded_by)
		VALUES ($1, 'url', $2, $3, $4)
		RETURNING id
	`, name, url, tags, uploadedBy).Scan(&id)
	return id, err
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	return s
}

func fallbackJSON(raw json.RawMessage, def string) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(def)
	}
	return raw
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
