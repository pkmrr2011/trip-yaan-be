package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type PublicHandler struct {
	pool    *pgxpool.Pool
	cache   *cache.RedisCache
	catalog *repository.CatalogRepo
	crmRepo *repository.CRMRepo
	catSvc  *service.CatalogService
	crmSvc  *service.CRMService
}

func NewPublicHandler(
	pool *pgxpool.Pool,
	redisCache *cache.RedisCache,
	catalog *repository.CatalogRepo,
	crmRepo *repository.CRMRepo,
	catSvc *service.CatalogService,
	crmSvc *service.CRMService,
) *PublicHandler {
	return &PublicHandler{
		pool:    pool,
		cache:   redisCache,
		catalog: catalog,
		crmRepo: crmRepo,
		catSvc:  catSvc,
		crmSvc:  crmSvc,
	}
}

func (h *PublicHandler) Health(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.pool.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "postgres": err.Error()})
		return
	}
	if h.cache != nil {
		if err := h.cache.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "redis": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "postgres": "up", "redis": "up"})
}

func (h *PublicHandler) GetHomepage(c *gin.Context) {
	market := c.DefaultQuery("market", "national")
	data, err := h.catSvc.GetPublicHomepage(c.Request.Context(), market)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	respondOK(c, data)
}

func (h *PublicHandler) ListPackages(c *gin.Context) {
	locID, err := parseOptionalUUIDQuery(c, "locationId")
	if err != nil {
		respondErr(c, err)
		return
	}
	catID, err := parseOptionalUUIDQuery(c, "categoryId")
	if err != nil {
		respondErr(c, err)
		return
	}
	limit, offset := parsePagination(c, 20, 50)

	items, err := h.catSvc.ListPublicPackages(c.Request.Context(), repository.PackageFilter{
		Market:     c.Query("market"),
		LocationID: locID,
		CategoryID: catID,
		TravelMode: c.Query("travelMode"),
		Query:      c.Query("q"),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		respondErr(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=60")
	respondOK(c, items)
}

func (h *PublicHandler) GetPackageBySlug(c *gin.Context) {
	pkg, err := h.catSvc.GetPublicPackageBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=120")
	respondOK(c, pkg)
}

func (h *PublicHandler) ListCategories(c *gin.Context) {
	items, err := h.catalog.ListCategories(c.Request.Context(), true)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *PublicHandler) ListLocations(c *gin.Context) {
	items, err := h.catalog.ListLocations(c.Request.Context(), c.Query("market"), true)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *PublicHandler) ListBundles(c *gin.Context) {
	items, err := h.catalog.ListBundles(c.Request.Context(), "published", c.Query("placement"))
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *PublicHandler) GetBundleBySlug(c *gin.Context) {
	item, err := h.catalog.GetBundleBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, item)
}

func (h *PublicHandler) GetConfig(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg, err := h.catSvc.GetPublicConfig(c.Request.Context(), key)
		if err != nil {
			respondErr(c, err)
			return
		}
		respondOK(c, cfg)
	}
}

func (h *PublicHandler) SubmitLead(c *gin.Context) {
	var req service.PublicLeadInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.crmSvc.SubmitPublicLead(c.Request.Context(), req)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondCreated(c, res)
}

func (h *PublicHandler) GetPrivateProposal(c *gin.Context) {
	token := c.Param("token")
	if len(token) < 32 {
		c.JSON(http.StatusNotFound, gin.H{"error": "proposal not found"})
		return
	}
	cp, err := h.crmSvc.GetPublicProposal(c.Request.Context(), token)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, cp)
}
