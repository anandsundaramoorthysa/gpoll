package votes

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"guvi-vote-polling/backend/internal/middleware"
)

type VoteRequest struct {
	OptionID string `json:"option_id" binding:"required"`
}

// Cast handles POST /api/polls/:id/vote (RequireAuth) — voting requires an
// account; the voter identity is the account's user ID, not an anonymous
// cookie, so one-vote-per-poll is tied to a real login.
func Cast(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		pollID := c.Param("id")
		voterID := c.GetString("user_id")

		var req VoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			middleware.Fail(c, 400, "option_id is required", err)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		counts, err := svc.CastVote(ctx, pollID, voterID, req.OptionID)
		switch err {
		case nil:
			c.JSON(200, gin.H{"counts": counts})
		case ErrPollNotFound:
			middleware.Fail(c, 404, "poll not found", err)
		case ErrPollClosed:
			middleware.Fail(c, 403, "poll is closed", err)
		case ErrInvalidOption:
			middleware.Fail(c, 400, "invalid option", err)
		case ErrAlreadyVoted:
			middleware.Fail(c, 409, "you have already voted on this poll", err)
		default:
			middleware.Fail(c, 500, "could not record vote", err)
		}
	}
}

// Results handles GET /api/polls/:id/results (public).
func Results(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		pollID := c.Param("id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		counts, err := svc.Results(ctx, pollID)
		if err != nil {
			middleware.Fail(c, 500, "could not fetch results", err)
			return
		}
		c.JSON(200, gin.H{"counts": counts})
	}
}
