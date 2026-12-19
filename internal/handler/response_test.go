package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRespondErrMappings(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		err      error
		wantCode int
	}{
		{"validation", http.MethodPost, domain.NewValidationError("bad date"), http.StatusBadRequest},
		{"not found", http.MethodGet, domain.ErrNotFound, http.StatusNotFound},
		{"proposal draft", http.MethodGet, domain.ErrProposalDraft, http.StatusNotFound},
		{"proposal expired", http.MethodGet, domain.ErrProposalExpired, http.StatusGone},
		{"pg unique", http.MethodPost, &pgconn.PgError{Code: "23505"}, http.StatusConflict},
		{"pg fk delete", http.MethodDelete, &pgconn.PgError{Code: "23503"}, http.StatusConflict},
		{"pg fk insert", http.MethodPost, &pgconn.PgError{Code: "23503"}, http.StatusBadRequest},
		{"internal", http.MethodGet, errors.New("db password leaked"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(tc.method, "/test", nil)
			respondErr(c, tc.err)
			if w.Code != tc.wantCode {
				t.Fatalf("got status %d, want %d (body: %s)", w.Code, tc.wantCode, w.Body.String())
			}
			if tc.wantCode == http.StatusInternalServerError && w.Body.String() != `{"error":"internal server error"}` {
				t.Fatalf("expected masked internal error, got: %s", w.Body.String())
			}
		})
	}
}

func TestParsePaginationAndUUID(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test?limit=500&offset=-5&leadId=not-a-uuid", nil)

	limit, offset := parsePagination(c, 20, 100)
	if limit != 100 || offset != 0 {
		t.Fatalf("expected clamped (100, 0), got (%d, %d)", limit, offset)
	}
	if _, err := parseOptionalUUIDQuery(c, "leadId"); err == nil {
		t.Fatal("expected error for invalid UUID query param")
	}
}
