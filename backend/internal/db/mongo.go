// Package db wires up the MongoDB connection and startup indexes.
package db

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson"
)

// Connect dials MongoDB and returns the database handle.
// It uses the caller's context deadline as-is (no inner timeout here) so the
// caller's chosen timeout (e.g. main.go's cold-start allowance) actually applies;
// an earlier version re-wrapped this with its own fixed 10s timeout, silently
// capping any longer timeout the caller set.
func Connect(ctx context.Context, uri, dbName string) (*mongo.Client, *mongo.Database, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, nil, err
	}
	return client, client.Database(dbName), nil
}

// EnsureIndexes creates the indexes the app depends on for correctness
// (unique email, unique one-vote-per-voter) so they exist even on a fresh DB.
func EnsureIndexes(ctx context.Context, database *mongo.Database) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	usersIdx := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	if _, err := database.Collection("users").Indexes().CreateOne(ctx, usersIdx); err != nil {
		return err
	}

	votesIdx := mongo.IndexModel{
		Keys:    bson.D{{Key: "poll_id", Value: 1}, {Key: "voter_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	if _, err := database.Collection("votes").Indexes().CreateOne(ctx, votesIdx); err != nil {
		return err
	}

	return nil
}
