package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

type FollowUpHandler struct {
	crmRepo *repository.CRMRepo
}

func NewFollowUpHandler(crmRepo *repository.CRMRepo) *FollowUpHandler {
	return &FollowUpHandler{crmRepo: crmRepo}
}

type createFollowUpRequest struct {
	LeadID      *uuid.UUID `json:"leadId"`
	BookingID   *uuid.UUID `json:"bookingId"`
	AssignedTo  *uuid.UUID `json:"assignedTo"`
	Channel     string     `json:"channel" binding:"required,oneof=call whatsapp email meeting"`
	ScheduledAt time.Time  `json:"scheduledAt" binding:"required"`
	Note        string     `json:"note" binding:"max=2000"`
}

func (h *FollowUpHandler) Create(c *gin.Context) {
	var req createFollowUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.LeadID == nil && req.BookingID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "either leadId or bookingId is required"})
		return
	}
	out, err := h.crmRepo.CreateFollowUp(c.Request.Context(), &domain.FollowUp{
		LeadID:      req.LeadID,
		BookingID:   req.BookingID,
		AssignedTo:  req.AssignedTo,
		Channel:     req.Channel,
		Status:      "pending",
		ScheduledAt: req.ScheduledAt,
		Note:        req.Note,
	})
	if err != nil {
		respondErr(c, err)
		return
	}
	respondCreated(c, out)
}

func (h *FollowUpHandler) Queue(c *gin.Context) {
	assignedTo, err := parseOptionalUUIDQuery(c, "assignedTo")
	if err != nil {
		respondErr(c, err)
		return
	}
	var dueBefore *time.Time
	if c.Query("dueOnly") == "true" {
		now := time.Now().UTC()
		dueBefore = &now
	}
	limit, _ := parsePagination(c, 50, 100)
	items, err := h.crmRepo.ListFollowUpQueue(c.Request.Context(), assignedTo, c.DefaultQuery("status", "pending"), dueBefore, limit)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *FollowUpHandler) Complete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid follow-up id"})
		return
	}
	var req struct {
		Outcome string `json:"outcome" binding:"required,oneof=connected no_answer callback_requested quote_sent payment_promised confirmed not_interested"`
		Note    string `json:"note" binding:"max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.crmRepo.CompleteFollowUp(c.Request.Context(), id, req.Outcome, req.Note)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}
