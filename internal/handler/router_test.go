package handler

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/config"
	"github.com/pkmrr2011/tripyaan-backend/internal/service"
)

func newTestRouter() http.Handler {
	cfg := &config.Config{
		AppEnv:           "test",
		CORSOrigins:      []string{"http://localhost:3000"},
		JWTAccessSecret:  "test_access_secret_at_least_32_characters",
		JWTRefreshSecret: "test_refresh_secret_at_least_32_characters",
		JWTAccessTTL:     15 * time.Minute,
		JWTRefreshTTL:    24 * time.Hour,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	jwtMgr := auth.NewJWTManager(cfg.JWTAccessSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	crmSvc := service.NewCRMService(nil, nil)

	return NewRouter(cfg, log, nil, jwtMgr, Handlers{
		Public:        NewPublicHandler(nil, nil, nil, nil, nil, crmSvc),
		Auth:          NewAuthHandler(nil, jwtMgr, nil, cfg),
		Media:         NewMediaHandler(nil, nil),
		Banner:        NewBannerHandler(nil, nil),
		Category:      NewCategoryHandler(nil, nil),
		Location:      NewLocationHandler(nil, nil),
		Package:       NewPackageHandler(nil, nil),
		Bundle:        NewBundleHandler(nil, nil),
		Config:        NewConfigHandler(nil, nil),
		Lead:          NewLeadHandler(nil, crmSvc),
		CustomPackage: NewCustomPackageHandler(nil, crmSvc),
		Booking:       NewBookingHandler(nil, crmSvc),
		FollowUp:      NewFollowUpHandler(nil),
	})
}

func TestRouterAuthAndValidation(t *testing.T) {
	r := newTestRouter()
	jwtMgr := auth.NewJWTManager("test_access_secret_at_least_32_characters", "test_refresh_secret_at_least_32_characters", time.Minute, time.Hour)
	pair, err := jwtMgr.GeneratePair(uuid.New(), "admin@tripyaan.com", "Aman", "admin")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unauthenticated admin route returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/leads", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("lead without phone or email returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/public/leads", bytes.NewBufferString(`{"source":"package-modal","fullName":"Test"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("banner with invalid placement returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/banners", bytes.NewBufferString(`{"placement":"invalid","market":"national","title":"Hero","desktopMediaId":"`+uuid.NewString()+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("follow-up without leadId or bookingId returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/follow-ups", bytes.NewBufferString(`{"channel":"call","scheduledAt":"2026-12-20T10:00:00Z"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
		}
	})
}
