package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type LocationHandler struct {
	catalog *repository.CatalogRepo
	catSvc  *service.CatalogService
}

func NewLocationHandler(catalog *repository.CatalogRepo, catSvc *service.CatalogService) *LocationHandler {
	return &LocationHandler{catalog: catalog, catSvc: catSvc}
}

type upsertLocationRequest struct {
	Slug          string    `json:"slug" binding:"required,max=120"`
	Name          string    `json:"name" binding:"required,max=150"`
	Region        string    `json:"region" binding:"required,max=150"`
	Country       string    `json:"country" binding:"required,max=120"`
	Market        string    `json:"market" binding:"required,oneof=domestic international"`
	MediaID       uuid.UUID `json:"mediaId" binding:"required"`
	StartingPrice int       `json:"startingPrice" binding:"min=0"`
	Tagline       string    `json:"tagline" binding:"max=500"`
	IsVisible     *bool     `json:"isVisible"`
	SortOrder     int       `json:"sortOrder"`
}

func (h *LocationHandler) List(c *gin.Context) {
	items, err := h.catalog.ListLocations(c.Request.Context(), c.Query("market"), false)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *LocationHandler) Upsert(c *gin.Context) {
	var req upsertLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	isVisible := true
	if req.IsVisible != nil {
		isVisible = *req.IsVisible
	}
	loc := domain.Location{
		Slug:          req.Slug,
		Name:          req.Name,
		Region:        req.Region,
		Country:       req.Country,
		Market:        req.Market,
		MediaID:       req.MediaID,
		StartingPrice: req.StartingPrice,
		Tagline:       req.Tagline,
		IsVisible:     isVisible,
		SortOrder:     req.SortOrder,
	}
	if idStr := c.Param("id"); idStr != "" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid location id"})
			return
		}
		loc.ID = id
	}
	out, err := h.catalog.UpsertLocation(c.Request.Context(), &loc)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, out)
}

func (h *LocationHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid location id"})
		return
	}
	if err := h.catalog.DeleteLocation(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, gin.H{"deleted": true})
}
