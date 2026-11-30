package polls

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const voterCookieName = "voter_id"
const voterCookieMaxAge = 365 * 24 * 60 * 60 // 1 year, seconds

// secureCookies controls the cookie's Secure flag. Browsers refuse to store
// a Secure cookie over plain HTTP, so this must be false for local dev
// (http://localhost) and true once deployed behind HTTPS. Set once at
// startup via SetSecureCookies.
var secureCookies = true

// SetSecureCookies configures whether the voter_id cookie is marked Secure.
// Call once from main() based on the deploy environment.
func SetSecureCookies(secure bool) {
	secureCookies = secure
}

// EnsureVoterID returns the voter_id cookie value, issuing a fresh
// httpOnly/SameSite=Lax UUID cookie if none is present yet. This is
// the anonymous identity used for one-vote-per-poll enforcement.
func EnsureVoterID(c *gin.Context) string {
	if v, err := c.Cookie(voterCookieName); err == nil && v != "" {
		return v
	}
	voterID := uuid.NewString()
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(voterCookieName, voterID, voterCookieMaxAge, "/", "", secureCookies, true)
	return voterID
}
