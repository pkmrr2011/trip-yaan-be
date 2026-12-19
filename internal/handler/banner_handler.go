package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type BannerHandler struct {
	media  *repository.MediaBannerRepo
	catSvc *service.CatalogService
}

func NewBannerHandler(media *repository.MediaBannerRepo, catSvc *service.CatalogService) *BannerHandler {
	return &BannerHandler{media: media, catSvc: catSvc}
}

type upsertBannerRequest struct {
	Placement      string     `json:"placement" binding:"required,oneof=hero spotlight build_trip why_us offer_strip locations_header international_header"`
	Market         string     `json:"market" binding:"required,oneof=national international both"`
	Eyebrow        string     `json:"eyebrow" binding:"max=120"`
	Title          string     `json:"title" binding:"required,max=255"`
	Subtitle       string     `json:"subtitle" binding:"max=2000"`
	CTALabel       string     `json:"ctaLabel" binding:"max=80"`
	CTAHref        string     `json:"ctaHref" binding:"max=500"`
	DesktopMediaID uuid.UUID  `json:"desktopMediaId" binding:"required"`
	MobileMediaID  *uuid.UUID `json:"mobileMediaId"`
	SortOrder      int        `json:"sortOrder"`
	IsActive       *bool      `json:"isActive"`
}

func (h *BannerHandler) List(c *gin.Context) {
	items, err := h.media.ListBanners(c.Request.Context(), c.Query("market"), false)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *BannerHandler) Upsert(c *gin.Context) {
	var req upsertBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	b := domain.Banner{
		Placement:      req.Placement,
		Market:         req.Market,
		Eyebrow:        req.Eyebrow,
		Title:          req.Title,
		Subtitle:       req.Subtitle,
		CTALabel:       req.CTALabel,
		CTAHref:        req.CTAHref,
		DesktopMediaID: req.DesktopMediaID,
		MobileMediaID:  req.MobileMediaID,
		SortOrder:      req.SortOrder,
		IsActive:       isActive,
	}
	if idStr := c.Param("id"); idStr != "" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid banner id"})
			return
		}
		b.ID = id
	}
	out, err := h.media.UpsertBanner(c.Request.Context(), &b)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, out)
}

func (h *BannerHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid banner id"})
		return
	}
	if err := h.media.DeleteBanner(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, gin.H{"deleted": true})
}
