package handler

import (
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
)

type MetricsHandler struct {
	pool  *pgxpool.Pool
	cache *cache.RedisCache
}

func NewMetricsHandler(pool *pgxpool.Pool, redisCache *cache.RedisCache) *MetricsHandler {
	return &MetricsHandler{pool: pool, cache: redisCache}
}

func (h *MetricsHandler) Get(c *gin.Context) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	pgStat := h.pool.Stat()
	out := gin.H{
		"runtime": gin.H{
			"goroutines": runtime.NumGoroutine(),
			"allocMB":    mem.Alloc / (1024 * 1024),
			"sysMB":      mem.Sys / (1024 * 1024),
			"numGC":      mem.NumGC,
		},
		"postgres": gin.H{
			"totalConns":    pgStat.TotalConns(),
			"idleConns":     pgStat.IdleConns(),
			"acquiredConns": pgStat.AcquiredConns(),
			"maxConns":      pgStat.MaxConns(),
		},
	}
	if h.cache != nil {
		rs := h.cache.Client().PoolStats()
		out["redis"] = gin.H{
			"hits":       rs.Hits,
			"misses":     rs.Misses,
			"totalConns": rs.TotalConns,
			"idleConns":  rs.IdleConns,
		}
	}
	respondOK(c, out)
}
