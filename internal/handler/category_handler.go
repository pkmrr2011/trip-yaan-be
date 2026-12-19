package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type CategoryHandler struct {
	catalog *repository.CatalogRepo
	catSvc  *service.CatalogService
}

func NewCategoryHandler(catalog *repository.CatalogRepo, catSvc *service.CatalogService) *CategoryHandler {
	return &CategoryHandler{catalog: catalog, catSvc: catSvc}
}

type upsertCategoryRequest struct {
	Slug        string    `json:"slug" binding:"required,max=120"`
	Name        string    `json:"name" binding:"required,max=100"`
	Title       string    `json:"title" binding:"required,max=180"`
	Description string    `json:"description" binding:"max=2000"`
	MediaID     uuid.UUID `json:"mediaId" binding:"required"`
	IsVisible   *bool     `json:"isVisible"`
	SortOrder   int       `json:"sortOrder"`
}

func (h *CategoryHandler) List(c *gin.Context) {
	items, err := h.catalog.ListCategories(c.Request.Context(), false)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *CategoryHandler) Upsert(c *gin.Context) {
	var req upsertCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	isVisible := true
	if req.IsVisible != nil {
		isVisible = *req.IsVisible
	}
	cat := domain.Category{
		Slug:        req.Slug,
		Name:        req.Name,
		Title:       req.Title,
		Description: req.Description,
		MediaID:     req.MediaID,
		IsVisible:   isVisible,
		SortOrder:   req.SortOrder,
	}
	if idStr := c.Param("id"); idStr != "" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
			return
		}
		cat.ID = id
	}
	out, err := h.catalog.UpsertCategory(c.Request.Context(), &cat)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, out)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}
	if err := h.catalog.DeleteCategory(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, gin.H{"deleted": true})
}
