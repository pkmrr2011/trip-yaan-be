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

type PackageHandler struct {
	catalog *repository.CatalogRepo
	catSvc  *service.CatalogService
}

func NewPackageHandler(catalog *repository.CatalogRepo, catSvc *service.CatalogService) *PackageHandler {
	return &PackageHandler{catalog: catalog, catSvc: catSvc}
}

type upsertPackageRequest struct {
	Slug          string          `json:"slug" binding:"required,max=160"`
	TripCode      string          `json:"tripCode" binding:"required,max=60"`
	Status        string          `json:"status" binding:"required,oneof=published draft"`
	Market        string          `json:"market" binding:"required,oneof=domestic international"`
	Title         string          `json:"title" binding:"required,max=255"`
	LocationID    *uuid.UUID      `json:"locationId"`
	CategoryIDs   []uuid.UUID     `json:"categoryIds"`
	Nights        int16           `json:"nights" binding:"min=0"`
	Days          int16           `json:"days" binding:"required,min=1"`
	Stops         string          `json:"stops" binding:"max=500"`
	Summary       string          `json:"summary" binding:"required"`
	CoverMediaID  uuid.UUID       `json:"coverMediaId" binding:"required"`
	Gallery       json.RawMessage `json:"gallery"`
	Rating        float64         `json:"rating" binding:"min=0,max=5"`
	ReviewsCount  int             `json:"reviewsCount" binding:"min=0"`
	OriginalPrice int             `json:"originalPrice" binding:"min=0"`
	DefaultMode   string          `json:"defaultMode" binding:"required,oneof=Flight Train Bus Cab"`
	Modes         json.RawMessage `json:"modes"`
	StyleTags     []string        `json:"styleTags"`
	MetaNotes     json.RawMessage `json:"metaNotes"`
	Highlights    json.RawMessage `json:"highlights"`
	Route         json.RawMessage `json:"route"`
	Itinerary     json.RawMessage `json:"itinerary"`
	Included      json.RawMessage `json:"included"`
	Excluded      []string        `json:"excluded"`
}

func (h *PackageHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid package id"})
		return
	}
	item, err := h.catalog.GetPackageByID(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, item)
}

func (h *PackageHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c, 50, 100)
	items, err := h.catalog.ListPackages(c.Request.Context(), repository.PackageFilter{
		Status:     c.Query("status"),
		Market:     c.Query("market"),
		TravelMode: c.Query("travelMode"),
		Query:      c.Query("q"),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *PackageHandler) Upsert(c *gin.Context) {
	var req upsertPackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Rating == 0 {
		req.Rating = 4.8
	}
	pkg := domain.Package{
		Slug:          req.Slug,
		TripCode:      req.TripCode,
		Status:        req.Status,
		Market:        req.Market,
		Title:         req.Title,
		LocationID:    req.LocationID,
		CategoryIDs:   req.CategoryIDs,
		Nights:        req.Nights,
		Days:          req.Days,
		Stops:         req.Stops,
		Summary:       req.Summary,
		CoverMediaID:  req.CoverMediaID,
		Gallery:       req.Gallery,
		Rating:        req.Rating,
		ReviewsCount:  req.ReviewsCount,
		OriginalPrice: req.OriginalPrice,
		DefaultMode:   req.DefaultMode,
		Modes:         req.Modes,
		StyleTags:     req.StyleTags,
		MetaNotes:     req.MetaNotes,
		Highlights:    req.Highlights,
		Route:         req.Route,
		Itinerary:     req.Itinerary,
		Included:      req.Included,
		Excluded:      req.Excluded,
	}
	if idStr := c.Param("id"); idStr != "" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid package id"})
			return
		}
		pkg.ID = id
	}
	out, err := h.catalog.UpsertPackage(c.Request.Context(), &pkg)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, out)
}

func (h *PackageHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid package id"})
		return
	}
	if err := h.catalog.DeletePackage(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, gin.H{"deleted": true})
}
