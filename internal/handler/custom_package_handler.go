package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/middleware"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type CustomPackageHandler struct {
	crmRepo *repository.CRMRepo
	crmSvc  *service.CRMService
}

func NewCustomPackageHandler(crmRepo *repository.CRMRepo, crmSvc *service.CRMService) *CustomPackageHandler {
	return &CustomPackageHandler{crmRepo: crmRepo, crmSvc: crmSvc}
}

type createCustomPackageRequest struct {
	LeadID             uuid.UUID       `json:"leadId" binding:"required"`
	BasePackageID      *uuid.UUID      `json:"basePackageId"`
	Status             string          `json:"status" binding:"omitempty,oneof=draft submitted quoted accepted expired"`
	Title              string          `json:"title" binding:"required,max=255"`
	Destination        string          `json:"destination" binding:"required,max=150"`
	CoverMediaID       *uuid.UUID      `json:"coverMediaId"`
	Gallery            json.RawMessage `json:"gallery"`
	Travellers         string          `json:"travellers" binding:"max=120"`
	TravelDates        string          `json:"travelDates" binding:"max=150"`
	QuotedPrice        int             `json:"quotedPrice" binding:"min=0"`
	ValidUntil         *string         `json:"validUntil"`
	PersonalNote       string          `json:"personalNote" binding:"max=3000"`
	JourneyPreferences json.RawMessage `json:"journeyPreferences"`
	PackageData        json.RawMessage `json:"packageData"`
}

func (h *CustomPackageHandler) List(c *gin.Context) {
	leadID, err := parseOptionalUUIDQuery(c, "leadId")
	if err != nil {
		respondErr(c, err)
		return
	}
	limit, offset := parsePagination(c, 50, 100)
	items, err := h.crmRepo.ListCustomPackages(c.Request.Context(), leadID, limit, offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *CustomPackageHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid custom package id"})
		return
	}
	out, err := h.crmRepo.GetCustomPackageByID(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}

func (h *CustomPackageHandler) Create(c *gin.Context) {
	var req createCustomPackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tok, err := auth.GenerateAccessToken32()
	if err != nil {
		respondErr(c, err)
		return
	}
	var adminID *uuid.UUID
	if claims := middleware.GetAdminClaims(c); claims != nil {
		adminID = &claims.UserID
	}
	cp := domain.CustomPackage{
		Code:               fmt.Sprintf("CP-%d-%s", time.Now().UTC().Year(), uuid.NewString()[:6]),
		AccessToken:        tok,
		LeadID:             req.LeadID,
		BasePackageID:      req.BasePackageID,
		CreatedByType:      "admin",
		CreatedByAdminID:   adminID,
		Status:             req.Status,
		Title:              req.Title,
		Destination:        req.Destination,
		CoverMediaID:       req.CoverMediaID,
		Gallery:            req.Gallery,
		Travellers:         req.Travellers,
		TravelDates:        req.TravelDates,
		QuotedPrice:        req.QuotedPrice,
		ValidUntil:         req.ValidUntil,
		PersonalNote:       req.PersonalNote,
		JourneyPreferences: req.JourneyPreferences,
		PackageData:        req.PackageData,
	}
	out, err := h.crmRepo.CreateCustomPackage(c.Request.Context(), &cp)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondCreated(c, out)
}

func (h *CustomPackageHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid custom package id"})
		return
	}
	var req service.UpdateCustomPackageInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.crmSvc.UpdateCustomPackage(c.Request.Context(), id, req)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}
