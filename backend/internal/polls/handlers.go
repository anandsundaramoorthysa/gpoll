package polls

import (
	"context"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"guvi-vote-polling/backend/internal/middleware"
)

type Handler struct {
	Polls *mongo.Collection
	Votes *mongo.Collection
	RDB   *redis.Client
}

func NewHandler(polls, votes *mongo.Collection, rdb *redis.Client) *Handler {
	return &Handler{Polls: polls, Votes: votes, RDB: rdb}
}

// Create handles POST /api/polls (RequireAuth).
func (h *Handler) Create(c *gin.Context) {
	var req CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.Fail(c, 400, "question must be 3-200 chars and options 2-10 items of 1-100 chars each", err)
		return
	}

	options := make([]Option, 0, len(req.Options))
	seen := map[string]bool{}
	for _, raw := range req.Options {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			middleware.Fail(c, 400, "options cannot be blank", nil)
			return
		}
		key := strings.ToLower(trimmed)
		if seen[key] {
			middleware.Fail(c, 400, "duplicate options are not allowed", nil)
			return
		}
		seen[key] = true
		options = append(options, Option{
			ID:   uuid.NewString(),
			Text: html.EscapeString(trimmed), // escaped before storage to prevent stored XSS
		})
	}

	userID := c.GetString("user_id")
	poll := Poll{
		ID:        uuid.NewString(),
		Question:  html.EscapeString(strings.TrimSpace(req.Question)),
		Options:   options,
		CreatorID: userID,
		CreatedAt: time.Now().UTC(),
		IsClosed:  false,
		Counts:    map[string]int{},
	}
	for _, o := range options {
		poll.Counts[o.ID] = 0
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := h.Polls.InsertOne(ctx, poll); err != nil {
		middleware.Fail(c, 500, "could not create poll", err)
		return
	}
	c.JSON(201, poll)
}

// Get handles GET /api/polls/:id (public, OptionalAuth). Anyone can view a
// poll and its live results, but "have you voted" can only be answered when
// the caller is logged in — voting itself requires an account.
func (h *Handler) Get(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll Poll
	if err := h.Polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll); err != nil {
		middleware.Fail(c, 404, "poll not found", err)
		return
	}

	resp := gin.H{"poll": poll, "has_voted": false}

	if userID != "" {
		var vote struct {
			OptionID string `bson:"option_id"`
		}
		err := h.Votes.FindOne(ctx, bson.M{"poll_id": id, "voter_id": userID}).Decode(&vote)
		if err == nil {
			resp["has_voted"] = true
			resp["your_option_id"] = vote.OptionID
		}
	}

	c.JSON(200, resp)
}

// ListMine handles GET /api/me/polls (RequireAuth).
func (h *Handler) ListMine(c *gin.Context) {
	userID := c.GetString("user_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	cur, err := h.Polls.Find(ctx, bson.M{"creator_id": userID})
	if err != nil {
		middleware.Fail(c, 500, "could not list polls", err)
		return
	}
	defer cur.Close(ctx)

	polls := []Poll{}
	if err := cur.All(ctx, &polls); err != nil {
		middleware.Fail(c, 500, "could not list polls", err)
		return
	}
	c.JSON(200, polls)
}

// Close handles PATCH /api/polls/:id/close (RequireAuth, must be the creator).
func (h *Handler) Close(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll Poll
	if err := h.Polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll); err != nil {
		middleware.Fail(c, 404, "poll not found", err)
		return
	}
	if poll.CreatorID != userID {
		middleware.Fail(c, 403, "only the poll creator can close it", nil)
		return
	}

	if _, err := h.Polls.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"is_closed": true}}); err != nil {
		middleware.Fail(c, 500, "could not close poll", err)
		return
	}
	c.JSON(200, gin.H{"closed": true})
}

// Delete handles DELETE /api/polls/:id (RequireAuth, must be the creator).
// Removes the poll, its votes, and its Redis state so nothing is left behind.
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll Poll
	if err := h.Polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll); err != nil {
		middleware.Fail(c, 404, "poll not found", err)
		return
	}
	if poll.CreatorID != userID {
		middleware.Fail(c, 403, "only the poll creator can delete it", nil)
		return
	}

	if _, err := h.Polls.DeleteOne(ctx, bson.M{"_id": id}); err != nil {
		middleware.Fail(c, 500, "could not delete poll", err)
		return
	}
	if _, err := h.Votes.DeleteMany(ctx, bson.M{"poll_id": id}); err != nil {
		middleware.Fail(c, 500, "could not delete poll votes", err)
		return
	}
	// Best-effort: Redis state is a cache of the vote data we already removed
	// above, so a failure here would just leave stale keys behind, not corrupt
	// anything — not worth failing the whole delete over.
	h.RDB.Del(ctx, fmt.Sprintf("poll:%s:voters", id), fmt.Sprintf("poll:%s:counts", id))

	c.JSON(200, gin.H{"deleted": true})
}
