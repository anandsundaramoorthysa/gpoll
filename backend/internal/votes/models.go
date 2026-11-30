package votes

import "time"

type Vote struct {
	ID       string    `bson:"_id" json:"id"`
	PollID   string    `bson:"poll_id" json:"poll_id"`
	VoterID  string    `bson:"voter_id" json:"voter_id"`
	OptionID string    `bson:"option_id" json:"option_id"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}
