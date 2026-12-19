package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/middleware"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

type BookingHandler struct {
	crmRepo *repository.CRMRepo
	crmSvc  *service.CRMService
}

func NewBookingHandler(crmRepo *repository.CRMRepo, crmSvc *service.CRMService) *BookingHandler {
	return &BookingHandler{crmRepo: crmRepo, crmSvc: crmSvc}
}

func (h *BookingHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c, 50, 100)
	items, err := h.crmRepo.ListBookings(c.Request.Context(), c.Query("bookingStatus"), c.Query("paymentStatus"), limit, offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, items)
}

func (h *BookingHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid booking id"})
		return
	}
	out, err := h.crmRepo.GetBookingByID(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}

func (h *BookingHandler) Create(c *gin.Context) {
	var req service.CreateBookingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.crmSvc.CreateBooking(c.Request.Context(), req)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondCreated(c, out)
}

func (h *BookingHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid booking id"})
		return
	}
	var req service.UpdateBookingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.crmSvc.UpdateBooking(c.Request.Context(), id, req)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}

func (h *BookingHandler) RecordOfflinePayment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid booking id"})
		return
	}
	var req service.RecordOfflinePaymentInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	recordedBy := "Admin"
	if claims := middleware.GetAdminClaims(c); claims != nil {
		recordedBy = claims.Name
	}
	out, err := h.crmSvc.RecordOfflinePayment(c.Request.Context(), id, recordedBy, req)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, out)
}
