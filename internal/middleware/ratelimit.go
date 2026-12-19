package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
)

var rateLimitScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
	redis.call("EXPIRE", KEYS[1], tonumber(ARGV[1]))
end
return current
`)

func RateLimit(redisCache *cache.RedisCache, bucket string, maxRequests int, window time.Duration) gin.HandlerFunc {
	windowSecs := max(1, int(window.Seconds()))
	return func(c *gin.Context) {
		if redisCache == nil {
			c.Next()
			return
		}

		key := fmt.Sprintf("rl:%s:%s", bucket, c.ClientIP())
		ctx := c.Request.Context()
		count, err := rateLimitScript.Run(ctx, redisCache.Client(), []string{key}, windowSecs).Int64()
		if err != nil {
			// Fail open on transient Redis issues so traffic isn't blackholed
			c.Next()
			return
		}

		remaining := max(0, maxRequests-int(count))
		c.Header("X-RateLimit-Limit", strconv.Itoa(maxRequests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if int(count) > maxRequests {
			c.Header("Retry-After", strconv.Itoa(windowSecs))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests, please try again shortly",
			})
			return
		}
		c.Next()
	}
}
