package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type LeadHandler struct {
	crmRepo *repository.CRMRepo
	crmSvc  *service.CRMService
}

func NewLeadHandler(crmRepo *repository.CRMRepo, crmSvc *service.CRMService) *LeadHandler {
	return &LeadHandler{crmRepo: crmRepo, crmSvc: crmSvc}
}

func (h *LeadHandler) List(c *gin.Context) {
	assignedTo, err := parseOptionalUUIDQuery(c, "assignedTo")
	if err != nil {
		respondErr(c, err)
		return
	}
	limit, offset := parsePagination(c, 50, 100)
	items, err := h.crmRepo.ListLeads(c.Request.Context(), c.Query("status"), assignedTo, limit, offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *LeadHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lead id"})
		return
	}
	out, err := h.crmRepo.GetLeadByID(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}

func (h *LeadHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lead id"})
		return
	}
	var req service.UpdateLeadInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.crmSvc.UpdateLead(c.Request.Context(), id, req)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}
