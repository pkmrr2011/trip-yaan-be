package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRequireAdminRBAC(t *testing.T) {
	mgr := auth.NewJWTManager(
		"access-secret-key-at-least-32-chars",
		"refresh-secret-key-at-least-32-chars",
		15*time.Minute,
		24*time.Hour,
	)
	editorPair, err := mgr.GeneratePair(uuid.New(), "ed@tripyaan.com", "Editor", "editor")
	if err != nil {
		t.Fatalf("GeneratePair failed: %v", err)
	}

	r := gin.New()
	r.GET("/admin-only", RequireAdmin(mgr, nil, "admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.GET("/editor-ok", RequireAdmin(mgr, nil, "admin", "editor"), func(c *gin.Context) {
		claims := GetAdminClaims(c)
		if claims == nil || claims.Role != "editor" {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusOK)
	})

	// 1. Unauthenticated
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	// 2. Forbidden role
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	req.Header.Set("Authorization", "Bearer "+editorPair.AccessToken)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}

	// 3. Allowed role via cookie
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/editor-ok", nil)
	req.AddCookie(&http.Cookie{Name: "ty_access", Value: editorPair.AccessToken})
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestCORSAndSecurityHeaders(t *testing.T) {
	r := gin.New()
	r.Use(SecurityHeaders(true), CORS([]string{"https://tripyaan.com"}))
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://tripyaan.com")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "https://tripyaan.com" {
		t.Fatalf("missing ACAO header")
	}
	if w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("missing security headers")
	}
}
