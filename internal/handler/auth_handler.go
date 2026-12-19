package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
	"github.com/pkmrr2011/tripyaan-backend/internal/config"
	"github.com/pkmrr2011/tripyaan-backend/internal/middleware"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

type AuthHandler struct {
	repo   *repository.AuthConfigRepo
	jwtMgr *auth.JWTManager
	cache  *cache.RedisCache
	cfg    *config.Config
}

func NewAuthHandler(repo *repository.AuthConfigRepo, jwtMgr *auth.JWTManager, redisCache *cache.RedisCache, cfg *config.Config) *AuthHandler {
	return &AuthHandler{repo: repo, jwtMgr: jwtMgr, cache: redisCache, cfg: cfg}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.repo.FindAdminByEmail(c.Request.Context(), req.Email)
	if err != nil || !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	ok, err := auth.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	pair, err := h.jwtMgr.GeneratePair(user.ID, user.Email, user.Name, user.Role)
	if err != nil {
		respondErr(c, err)
		return
	}

	h.setCookies(c, pair)
	respondOK(c, gin.H{
		"user": user,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshTok, err := c.Cookie("ty_refresh")
	if err != nil || refreshTok == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
		return
	}

	claims, err := h.jwtMgr.ParseRefresh(refreshTok)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}
	if h.cache != nil {
		if revoked, err := h.cache.IsSessionRevoked(c.Request.Context(), claims.ID); err == nil && revoked {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token revoked"})
			return
		}
		_ = h.cache.SetSessionRevoked(c.Request.Context(), claims.ID, time.Until(claims.ExpiresAt.Time))
	}

	user, err := h.repo.FindAdminByID(c.Request.Context(), claims.UserID)
	if err != nil || !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "account inactive"})
		return
	}

	pair, err := h.jwtMgr.GeneratePair(user.ID, user.Email, user.Name, user.Role)
	if err != nil {
		respondErr(c, err)
		return
	}
	h.setCookies(c, pair)
	respondOK(c, gin.H{"user": user})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if claims := middleware.GetAdminClaims(c); claims != nil && h.cache != nil && claims.ExpiresAt != nil {
		_ = h.cache.SetSessionRevoked(c.Request.Context(), claims.ID, time.Until(claims.ExpiresAt.Time))
	}
	if refreshTok, err := c.Cookie("ty_refresh"); err == nil && refreshTok != "" {
		if claims, err := h.jwtMgr.ParseRefresh(refreshTok); err == nil && h.cache != nil && claims.ExpiresAt != nil {
			_ = h.cache.SetSessionRevoked(c.Request.Context(), claims.ID, time.Until(claims.ExpiresAt.Time))
		}
	}
	c.SetSameSite(h.sameSiteMode())
	c.SetCookie("ty_access", "", -1, "/", h.cfg.CookieDomain, h.cfg.CookieSecure, true)
	c.SetCookie("ty_refresh", "", -1, "/", h.cfg.CookieDomain, h.cfg.CookieSecure, true)
	respondOK(c, gin.H{"loggedOut": true})
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := middleware.GetAdminClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	user, err := h.repo.FindAdminByID(c.Request.Context(), claims.UserID)
	if err != nil {
		respondErr(c, err)
		return
	}
	respondOK(c, user)
}

func (h *AuthHandler) sameSiteMode() http.SameSite {
	if h.cfg.CookieSameSite == "none" && h.cfg.CookieSecure {
		return http.SameSiteNoneMode
	}
	return http.SameSiteLaxMode
}

func (h *AuthHandler) setCookies(c *gin.Context, pair *auth.TokenPair) {
	c.SetSameSite(h.sameSiteMode())
	c.SetCookie("ty_access", pair.AccessToken, int(h.cfg.JWTAccessTTL.Seconds()), "/", h.cfg.CookieDomain, h.cfg.CookieSecure, true)
	c.SetCookie("ty_refresh", pair.RefreshToken, int(h.cfg.JWTRefreshTTL.Seconds()), "/", h.cfg.CookieDomain, h.cfg.CookieSecure, true)
}
