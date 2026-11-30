// Package realtime fans out live poll results to WebSocket clients via a
// Redis pub/sub channel per poll. One goroutine subscribes to Redis per
// *active* poll (ref-counted), torn down when its last client disconnects.
package realtime

import (
	"context"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"
)

type pollHub struct {
	clients map[chan []byte]bool
	cancel  context.CancelFunc
}

type Hub struct {
	rdb  *redis.Client
	mu   sync.Mutex
	hubs map[string]*pollHub
}

func NewHub(rdb *redis.Client) *Hub {
	return &Hub{rdb: rdb, hubs: map[string]*pollHub{}}
}

// Subscribe registers a new client for pollID, starting the Redis
// subscription if this is the first client for that poll. Returns a channel
// of message payloads and an unsubscribe func the caller must defer.
func (h *Hub) Subscribe(pollID string) (<-chan []byte, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan []byte, 16)

	ph, ok := h.hubs[pollID]
	if !ok {
		ctx, cancel := context.WithCancel(context.Background())
		ph = &pollHub{clients: map[chan []byte]bool{}, cancel: cancel}
		h.hubs[pollID] = ph
		go h.pump(ctx, pollID, ph)
	}
	ph.clients[ch] = true

	unsubscribe := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		ph, ok := h.hubs[pollID]
		if !ok {
			return
		}
		delete(ph.clients, ch)
		close(ch)
		if len(ph.clients) == 0 {
			ph.cancel()
			delete(h.hubs, pollID)
		}
	}

	return ch, unsubscribe
}

// pump reads from the poll's Redis channel and fans out to every subscribed
// client until ctx is cancelled (last client left) or Redis errors out.
func (h *Hub) pump(ctx context.Context, pollID string, ph *pollHub) {
	sub := h.rdb.Subscribe(ctx, fmt.Sprintf("poll:%s", pollID))
	defer sub.Close()

	msgCh := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgCh:
			if !ok {
				return
			}
			h.mu.Lock()
			for ch := range ph.clients {
				select {
				case ch <- []byte(msg.Payload):
				default: // slow client, drop rather than block the fan-out
				}
			}
			h.mu.Unlock()
		}
	}
}
