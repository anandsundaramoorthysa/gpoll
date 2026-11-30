package polls

import "time"

type Option struct {
	ID   string `bson:"id" json:"id"`
	Text string `bson:"text" json:"text"`
}

type Poll struct {
	ID        string         `bson:"_id" json:"id"`
	Question  string         `bson:"question" json:"question"`
	Options   []Option       `bson:"options" json:"options"`
	CreatorID string         `bson:"creator_id" json:"creator_id"`
	CreatedAt time.Time      `bson:"created_at" json:"created_at"`
	IsClosed  bool           `bson:"is_closed" json:"is_closed"`
	Counts    map[string]int `bson:"counts" json:"counts"`
}

type CreatePollRequest struct {
	Question string   `json:"question" binding:"required,min=3,max=200"`
	Options  []string `json:"options" binding:"required,min=2,max=10,dive,min=1,max=100"`
}
