package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

// Fail logs the real error server-side and sends a generic JSON error to the
// client, so internal details (Mongo/Redis errors etc.) never leak.
func Fail(c *gin.Context, status int, publicMsg string, err error) {
	if err != nil {
		log.Printf("[error] %s %s -> %s: %v", c.Request.Method, c.Request.URL.Path, publicMsg, err)
	}
	c.JSON(status, gin.H{"error": publicMsg})
}
