package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"guvi-vote-polling/backend/internal/auth"
)

// RequireAuth parses "Authorization: Bearer <token>", rejects invalid/expired
// tokens with 401, and sets "user_id" in the gin context on success.
func RequireAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			Fail(c, 401, "missing or invalid authorization header", nil)
			c.Abort()
			return
		}

		userID, err := auth.ParseToken(jwtSecret, parts[1])
		if err != nil {
			Fail(c, 401, "invalid or expired token", err)
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}

// OptionalAuth parses "Authorization: Bearer <token>" if present and sets
// "user_id" in the gin context on success, but never rejects the request —
// used for routes that are public (viewing a poll) but behave differently
// when the caller happens to be logged in (reporting whether *this* account
// already voted).
func OptionalAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" && parts[1] != "" {
			if userID, err := auth.ParseToken(jwtSecret, parts[1]); err == nil {
				c.Set("user_id", userID)
			}
		}
		c.Next()
	}
}
