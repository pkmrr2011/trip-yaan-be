package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"

	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/storage"
)

type CatalogService struct {
	catalog    *repository.CatalogRepo
	media      *repository.MediaBannerRepo
	authConfig *repository.AuthConfigRepo
	cache      *cache.RedisCache
	s3         *storage.S3Service
	sf         singleflight.Group
}

func NewCatalogService(
	catalog *repository.CatalogRepo,
	media *repository.MediaBannerRepo,
	authConfig *repository.AuthConfigRepo,
	redisCache *cache.RedisCache,
	s3 *storage.S3Service,
) *CatalogService {
	return &CatalogService{
		catalog:    catalog,
		media:      media,
		authConfig: authConfig,
		cache:      redisCache,
		s3:         s3,
	}
}

type HomepagePayload struct {
	Market     string            `json:"market"`
	Banners    []domain.Banner   `json:"banners"`
	Categories []domain.Category `json:"categories"`
	Locations  []domain.Location `json:"locations"`
	Bundles    []domain.Bundle   `json:"bundles"`
	Config     json.RawMessage   `json:"config"`
}

func (s *CatalogService) GetPublicHomepage(ctx context.Context, market string) (*HomepagePayload, error) {
	if market != "international" {
		market = "national"
	}
	cacheKey := "homepage:" + market
	if s.cache != nil {
		var cached HomepagePayload
		if ok, err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil && ok {
			return &cached, nil
		}
	}

	val, err, _ := s.sf.Do(cacheKey, func() (any, error) {
		locMarket := "domestic"
		if market == "international" {
			locMarket = "international"
		}

		var (
			banners    []domain.Banner
			categories []domain.Category
			locations  []domain.Location
			bundles    []domain.Bundle
			cfgRaw     = json.RawMessage(`{}`)
		)

		g, gCtx := errgroup.WithContext(ctx)
		g.Go(func() error {
			var err error
			banners, err = s.media.ListBanners(gCtx, market, true)
			return err
		})
		g.Go(func() error {
			var err error
			categories, err = s.catalog.ListCategories(gCtx, true)
			return err
		})
		g.Go(func() error {
			var err error
			locations, err = s.catalog.ListLocations(gCtx, locMarket, true)
			return err
		})
		g.Go(func() error {
			var err error
			bundles, err = s.catalog.ListBundles(gCtx, "published", market)
			return err
		})
		g.Go(func() error {
			cfg, err := s.authConfig.GetConfig(gCtx, "homepage_"+market)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return nil
				}
				return err
			}
			cfgRaw = cfg.Value
			return nil
		})
		if err := g.Wait(); err != nil {
			return nil, err
		}

		payload := &HomepagePayload{
			Market:     market,
			Banners:    banners,
			Categories: categories,
			Locations:  locations,
			Bundles:    bundles,
			Config:     cfgRaw,
		}
		if s.cache != nil {
			_ = s.cache.SetJSON(ctx, cacheKey, payload, 5*time.Minute)
		}
		return payload, nil
	})
	if err != nil {
		return nil, err
	}
	return val.(*HomepagePayload), nil
}

func (s *CatalogService) ListPublicPackages(ctx context.Context, f repository.PackageFilter) ([]domain.Package, error) {
	f.Status = "published"
	if f.Limit <= 0 || f.Limit > 50 {
		f.Limit = 20
	}
	keyBytes, _ := json.Marshal(f)
	sum := sha256.Sum256(keyBytes)
	cacheKey := "packages:list:" + hex.EncodeToString(sum[:8])

	if s.cache != nil {
		var cached []domain.Package
		if ok, err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil && ok {
			return cached, nil
		}
	}

	val, err, _ := s.sf.Do(cacheKey, func() (any, error) {
		items, err := s.catalog.ListPackages(ctx, f)
		if err != nil {
			return nil, err
		}
		if s.cache != nil {
			_ = s.cache.SetJSON(ctx, cacheKey, items, 5*time.Minute)
		}
		return items, nil
	})
	if err != nil {
		return nil, err
	}
	return val.([]domain.Package), nil
}

func (s *CatalogService) GetPublicPackageBySlug(ctx context.Context, slug string) (*domain.Package, error) {
	cacheKey := "packages:slug:" + slug
	if s.cache != nil {
		var cached domain.Package
		if ok, err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil && ok {
			return &cached, nil
		}
	}
	val, err, _ := s.sf.Do(cacheKey, func() (any, error) {
		pkg, err := s.catalog.GetPackageBySlug(ctx, slug, true)
		if err != nil {
			return nil, err
		}
		if s.cache != nil {
			_ = s.cache.SetJSON(ctx, cacheKey, pkg, 10*time.Minute)
		}
		return pkg, nil
	})
	if err != nil {
		return nil, err
	}
	return val.(*domain.Package), nil
}

func (s *CatalogService) GetPublicConfig(ctx context.Context, key string) (*domain.SiteConfig, error) {
	cacheKey := "config:" + key
	if s.cache != nil {
		var cached domain.SiteConfig
		if ok, err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil && ok {
			return &cached, nil
		}
	}
	val, err, _ := s.sf.Do(cacheKey, func() (any, error) {
		cfg, err := s.authConfig.GetConfig(ctx, key)
		if err != nil {
			return nil, err
		}
		if s.cache != nil {
			_ = s.cache.SetJSON(ctx, cacheKey, cfg, 15*time.Minute)
		}
		return cfg, nil
	})
	if err != nil {
		return nil, err
	}
	return val.(*domain.SiteConfig), nil
}

func (s *CatalogService) InvalidatePublicCache(ctx context.Context) {
	if s.cache == nil {
		return
	}
	_ = s.cache.Delete(ctx, "homepage:national", "homepage:international", "config:settings", "config:wizard")
	_ = s.cache.DeleteByPrefix(ctx, "packages:")
}

func (s *CatalogService) PresignUpload(ctx context.Context, folder, filename, mimeType string, size int64) (*storage.PresignResult, error) {
	return s.s3.PresignPut(ctx, folder, filename, mimeType, size)
}

func (s *CatalogService) DeleteMedia(ctx context.Context, id uuid.UUID) error {
	key, err := s.media.DeleteMedia(ctx, id)
	if err != nil {
		return err
	}
	if key != nil && *key != "" && s.s3 != nil {
		if err := s.s3.DeleteObject(ctx, *key); err != nil {
			return fmt.Errorf("deleted DB record but failed S3 cleanup: %w", err)
		}
	}
	return nil
}
