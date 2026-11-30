package votes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrPollNotFound  = errors.New("poll not found")
	ErrPollClosed    = errors.New("poll is closed")
	ErrInvalidOption = errors.New("invalid option")
	ErrAlreadyVoted  = errors.New("already voted")
)

type Service struct {
	Polls *mongo.Collection
	Votes *mongo.Collection
	RDB   *redis.Client
}

func NewService(polls, votesCol *mongo.Collection, rdb *redis.Client) *Service {
	return &Service{Polls: polls, Votes: votesCol, RDB: rdb}
}

func votersKey(pollID string) string { return fmt.Sprintf("poll:%s:voters", pollID) }
func countsKey(pollID string) string { return fmt.Sprintf("poll:%s:counts", pollID) }
func channel(pollID string) string   { return fmt.Sprintf("poll:%s", pollID) }

// pollShape is the subset of the poll document the vote service needs.
type pollShape struct {
	ID       string `bson:"_id"`
	IsClosed bool   `bson:"is_closed"`
	Options  []struct {
		ID string `bson:"id"`
	} `bson:"options"`
}

// CastVote validates the poll/option, enforces one-vote-per-voter (Redis
// fast path + Mongo unique-index backstop), updates the Redis counts hash,
// and publishes the fresh counts to the poll's pub/sub channel.
func (s *Service) CastVote(ctx context.Context, pollID, voterID, optionID string) (map[string]int, error) {
	var poll pollShape
	if err := s.Polls.FindOne(ctx, bson.M{"_id": pollID}).Decode(&poll); err != nil {
		return nil, ErrPollNotFound
	}
	if poll.IsClosed {
		return nil, ErrPollClosed
	}
	valid := false
	for _, o := range poll.Options {
		if o.ID == optionID {
			valid = true
			break
		}
	}
	if !valid {
		return nil, ErrInvalidOption
	}

	// Fast-path dedup: SADD returns 0 if voterID was already a member.
	added, err := s.RDB.SAdd(ctx, votersKey(pollID), voterID).Result()
	if err == nil && added == 0 {
		return nil, ErrAlreadyVoted
	}

	vote := Vote{
		ID:        uuid.NewString(),
		PollID:    pollID,
		VoterID:   voterID,
		OptionID:  optionID,
		CreatedAt: time.Now().UTC(),
	}
	if _, err := s.Votes.InsertOne(ctx, vote); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			// Lost the race against the Redis check (or Redis was cold).
			// The voter did vote before, so make sure the set reflects it.
			s.RDB.SAdd(ctx, votersKey(pollID), voterID)
			return nil, ErrAlreadyVoted
		}
		return nil, err
	}

	// Redis is the fast read path for live counts.
	s.RDB.HIncrBy(ctx, countsKey(pollID), optionID, 1)
	// Mongo's denormalized counter is best-effort; Redis/votes stay authoritative.
	s.Polls.UpdateOne(ctx, bson.M{"_id": pollID}, bson.M{"$inc": bson.M{"counts." + optionID: 1}})

	counts, err := s.readCountsFromRedis(ctx, pollID)
	if err != nil {
		return nil, err
	}

	if payload, err := json.Marshal(counts); err == nil {
		s.RDB.Publish(ctx, channel(pollID), payload)
	}

	return counts, nil
}

// Results reads current counts from the Redis hash, rebuilding it from the
// durable votes collection if it's missing (cold cache).
func (s *Service) Results(ctx context.Context, pollID string) (map[string]int, error) {
	exists, err := s.RDB.Exists(ctx, countsKey(pollID)).Result()
	if err == nil && exists == 1 {
		return s.readCountsFromRedis(ctx, pollID)
	}

	// Cold path: rebuild from Mongo votes, then repopulate Redis.
	counts, err := s.rebuildCountsFromMongo(ctx, pollID)
	if err != nil {
		return nil, err
	}
	if len(counts) > 0 {
		pipe := s.RDB.Pipeline()
		for optionID, n := range counts {
			pipe.HSet(ctx, countsKey(pollID), optionID, n)
		}
		pipe.Exec(ctx)
	}
	return counts, nil
}

func (s *Service) readCountsFromRedis(ctx context.Context, pollID string) (map[string]int, error) {
	raw, err := s.RDB.HGetAll(ctx, countsKey(pollID)).Result()
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(raw))
	for k, v := range raw {
		var n int
		fmt.Sscanf(v, "%d", &n)
		counts[k] = n
	}
	return counts, nil
}

func (s *Service) rebuildCountsFromMongo(ctx context.Context, pollID string) (map[string]int, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"poll_id": pollID}}},
		{{Key: "$group", Value: bson.M{"_id": "$option_id", "count": bson.M{"$sum": 1}}}},
	}
	cur, err := s.Votes.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	counts := map[string]int{}
	var rows []struct {
		ID    string `bson:"_id"`
		Count int    `bson:"count"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	for _, r := range rows {
		counts[r.ID] = r.Count
	}
	return counts, nil
}
