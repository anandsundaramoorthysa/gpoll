// Package redis (folder name) wires up the Redis client; the Go package is
// named rdb to avoid colliding with the go-redis "redis" package name at
// call sites that need both.
package rdb

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Connect parses a redis:// URL and returns a ready client.
func Connect(ctx context.Context, url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opt)
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return client, nil
}
