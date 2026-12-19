package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/middleware"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type ConfigHandler struct {
	authConfig *repository.AuthConfigRepo
	catSvc     *service.CatalogService
}

func NewConfigHandler(authConfig *repository.AuthConfigRepo, catSvc *service.CatalogService) *ConfigHandler {
	return &ConfigHandler{authConfig: authConfig, catSvc: catSvc}
}

func (h *ConfigHandler) Get(c *gin.Context) {
	cfg, err := h.authConfig.GetConfig(c.Request.Context(), c.Param("key"))
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, cfg)
}

func (h *ConfigHandler) Upsert(c *gin.Context) {
	var body struct {
		Value json.RawMessage `json:"value" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var updatedBy *uuid.UUID
	if claims := middleware.GetAdminClaims(c); claims != nil {
		updatedBy = &claims.UserID
	}
	cfg, err := h.authConfig.UpsertConfig(c.Request.Context(), c.Param("key"), body.Value, updatedBy)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.catSvc.InvalidatePublicCache(c.Request.Context())
	respondOK(c, cfg)
}
