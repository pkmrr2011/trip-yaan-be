package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/middleware"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type MediaHandler struct {
	media  *repository.MediaBannerRepo
	catSvc *service.CatalogService
}

func NewMediaHandler(media *repository.MediaBannerRepo, catSvc *service.CatalogService) *MediaHandler {
	return &MediaHandler{media: media, catSvc: catSvc}
}

type presignRequest struct {
	Folder   string `json:"folder" binding:"max=80"`
	Filename string `json:"filename" binding:"required,max=255"`
	MimeType string `json:"mimeType" binding:"required,max=100"`
	FileSize int64  `json:"fileSize" binding:"required,min=1"`
}

func (h *MediaHandler) Presign(c *gin.Context) {
	var req presignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.catSvc.PresignUpload(c.Request.Context(), req.Folder, req.Filename, req.MimeType, req.FileSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	respondOK(c, res)
}

type createMediaRequest struct {
	Name          string   `json:"name" binding:"required,max=255"`
	Kind          string   `json:"kind" binding:"required,oneof=upload url"`
	StorageKey    *string  `json:"storageKey"`
	PublicURL     string   `json:"publicUrl" binding:"required,url"`
	MimeType      *string  `json:"mimeType"`
	FileSizeBytes *int     `json:"fileSizeBytes"`
	Tags          []string `json:"tags"`
}

func (h *MediaHandler) Create(c *gin.Context) {
	var req createMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var uploader *uuid.UUID
	if claims := middleware.GetAdminClaims(c); claims != nil {
		uploader = &claims.UserID
	}
	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}
	item, err := h.media.CreateMedia(c.Request.Context(), &domain.MediaAsset{
		Name:          req.Name,
		Kind:          req.Kind,
		StorageKey:    req.StorageKey,
		PublicURL:     req.PublicURL,
		MimeType:      req.MimeType,
		FileSizeBytes: req.FileSizeBytes,
		Tags:          tags,
		UploadedBy:    uploader,
	})
	if err != nil {
		respondErr(c, err)
		return
	}
	respondCreated(c, item)
}

func (h *MediaHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c, 40, 100)
	items, err := h.media.ListMedia(c.Request.Context(), c.Query("tag"), limit, offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *MediaHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid media id"})
		return
	}
	if err := h.catSvc.DeleteMedia(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, gin.H{"deleted": true})
}
