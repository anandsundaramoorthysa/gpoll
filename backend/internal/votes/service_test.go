package votes

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"

	"guvi-vote-polling/backend/internal/polls"
)

// TestPollInputValidation exercises the validator rules on CreatePollRequest
// directly (too few options, empty question, oversized option).
func TestPollInputValidation(t *testing.T) {
	v := validator.New()
	v.SetTagName("binding") // gin's binding tag, same validator lib under a different tag name

	cases := []struct {
		name    string
		req     polls.CreatePollRequest
		wantErr bool
	}{
		{"valid", polls.CreatePollRequest{Question: "Cats or dogs?", Options: []string{"Cats", "Dogs"}}, false},
		{"too few options", polls.CreatePollRequest{Question: "Cats or dogs?", Options: []string{"Cats"}}, true},
		{"empty question", polls.CreatePollRequest{Question: "", Options: []string{"Cats", "Dogs"}}, true},
		{"oversized option", polls.CreatePollRequest{Question: "Cats or dogs?", Options: []string{"Cats", string(make([]byte, 101))}}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := v.Struct(tc.req)
			if tc.wantErr && err == nil {
				t.Fatalf("expected validation error, got none")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no validation error, got %v", err)
			}
		})
	}
}

// TestVoteDedup proves the Redis SADD fast path rejects a second vote from
// the same voter_id+poll_id, using miniredis so no live Redis is needed.
func TestVoteDedup(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	ctx := context.Background()

	pollID := "poll-1"
	voterID := "voter-1"

	first, err := client.SAdd(ctx, votersKey(pollID), voterID).Result()
	if err != nil {
		t.Fatalf("first SAdd: %v", err)
	}
	if first != 1 {
		t.Fatalf("expected first vote to be accepted (SAdd=1), got %d", first)
	}

	second, err := client.SAdd(ctx, votersKey(pollID), voterID).Result()
	if err != nil {
		t.Fatalf("second SAdd: %v", err)
	}
	if second != 0 {
		t.Fatalf("expected duplicate vote to be rejected (SAdd=0), got %d", second)
	}
}
