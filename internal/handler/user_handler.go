package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

type UserHandler struct {
	repo *repository.AuthConfigRepo
}

func NewUserHandler(repo *repository.AuthConfigRepo) *UserHandler {
	return &UserHandler{repo: repo}
}

type createAdminUserRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Name     string `json:"name" binding:"required,max=120"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Role     string `json:"role" binding:"required,oneof=admin editor planner"`
}

type updateAdminUserRequest struct {
	Name     string `json:"name" binding:"required,max=120"`
	Role     string `json:"role" binding:"required,oneof=admin editor planner"`
	IsActive *bool  `json:"isActive" binding:"required"`
}

func (h *UserHandler) List(c *gin.Context) {
	users, err := h.repo.ListAdminUsers(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, users)
}

func (h *UserHandler) Create(c *gin.Context) {
	var req createAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondErr(c, err)
		return
	}
	u, err := h.repo.CreateAdminUser(c.Request.Context(), req.Email, req.Name, hash, req.Role)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondCreated(c, u)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var req updateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := h.repo.UpdateAdminUser(c.Request.Context(), id, req.Name, req.Role, *req.IsActive)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, u)
}
