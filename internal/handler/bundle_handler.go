package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type BundleHandler struct {
	catalog *repository.CatalogRepo
	catSvc  *service.CatalogService
}

func NewBundleHandler(catalog *repository.CatalogRepo, catSvc *service.CatalogService) *BundleHandler {
	return &BundleHandler{catalog: catalog, catSvc: catSvc}
}

type upsertBundleRequest struct {
	Slug              string          `json:"slug" binding:"required,max=160"`
	Status            string          `json:"status" binding:"required,oneof=published draft"`
	Name              string          `json:"name" binding:"required,max=200"`
	Tagline           string          `json:"tagline" binding:"max=255"`
	Description       string          `json:"description" binding:"max=3000"`
	CoverMediaID      uuid.UUID       `json:"coverMediaId" binding:"required"`
	PackageIDs        []uuid.UUID     `json:"packageIds"`
	AddOns            json.RawMessage `json:"addOns"`
	DiscountType      string          `json:"discountType" binding:"required,oneof=none percent flat"`
	DiscountValue     int             `json:"discountValue" binding:"min=0"`
	HomepagePlacement string          `json:"homepagePlacement" binding:"required,oneof=none national international both"`
	ShowInOffers      bool            `json:"showInOffers"`
}

func (h *BundleHandler) List(c *gin.Context) {
	items, err := h.catalog.ListBundles(c.Request.Context(), c.Query("status"), c.Query("placement"))
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *BundleHandler) Upsert(c *gin.Context) {
	var req upsertBundleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b := domain.Bundle{
		Slug:              req.Slug,
		Status:            req.Status,
		Name:              req.Name,
		Tagline:           req.Tagline,
		Description:       req.Description,
		CoverMediaID:      req.CoverMediaID,
		PackageIDs:        req.PackageIDs,
		AddOns:            req.AddOns,
		DiscountType:      req.DiscountType,
		DiscountValue:     req.DiscountValue,
		HomepagePlacement: req.HomepagePlacement,
		ShowInOffers:      req.ShowInOffers,
	}
	if idStr := c.Param("id"); idStr != "" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bundle id"})
			return
		}
		b.ID = id
	}
	out, err := h.catalog.UpsertBundle(c.Request.Context(), &b)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, out)
}

func (h *BundleHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bundle id"})
		return
	}
	if err := h.catalog.DeleteBundle(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, gin.H{"deleted": true})
}
