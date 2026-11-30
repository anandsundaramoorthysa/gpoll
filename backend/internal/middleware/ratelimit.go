package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimit is a fixed-window counter: ratelimit:{ip}:{route} capped at
// `limit` requests per `window`, backed by Redis INCR+EXPIRE.
func RateLimit(client *redis.Client, route string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("ratelimit:%s:%s", c.ClientIP(), route)

		count, err := client.Incr(context.Background(), key).Result()
		if err != nil {
			// Redis down: fail open rather than blocking all traffic.
			c.Next()
			return
		}
		if count == 1 {
			client.Expire(context.Background(), key, window)
		}
		if count > int64(limit) {
			Fail(c, 429, "too many requests, please slow down", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
