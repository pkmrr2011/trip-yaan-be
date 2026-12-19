package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

func respondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func respondCreated(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

func respondErr(c *gin.Context, err error) {
	var valErr *domain.ValidationError
	if errors.As(err, &valErr) {
		c.JSON(http.StatusBadRequest, gin.H{"error": valErr.Message})
		return
	}
	if errors.Is(err, repository.ErrNotFound) || errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrProposalDraft) {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}
	if errors.Is(err, domain.ErrProposalExpired) {
		c.JSON(http.StatusGone, gin.H{"error": "this proposal has expired"})
		return
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			c.JSON(http.StatusConflict, gin.H{"error": "record already exists with the same unique value"})
			return
		case "23503":
			if c.Request.Method == http.MethodDelete {
				c.JSON(http.StatusConflict, gin.H{"error": "resource cannot be deleted because it is referenced by other records"})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "referenced resource does not exist"})
			}
			return
		case "22P02", "23502", "23514":
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input data: " + pgErr.Message})
			return
		}
	}
	slog.Error("unhandled internal error", "method", c.Request.Method, "path", c.Request.URL.Path, "error", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}

func parsePagination(c *gin.Context, defaultLimit, maxLimit int) (int, int) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultLimit)))
	if err != nil || limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

func parseOptionalUUIDQuery(c *gin.Context, param string) (*uuid.UUID, error) {
	v := c.Query(param)
	if v == "" {
		return nil, nil
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return nil, domain.NewValidationError("invalid %s parameter", param)
	}
	return &id, nil
}
