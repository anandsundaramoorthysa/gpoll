package realtime

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Serve handles GET /ws/polls/:id — upgrades the connection and streams
// every published counts update for that poll until the client disconnects.
// Only accepts handshakes whose Origin header matches frontendOrigin, since
// browsers don't enforce CORS on the WS upgrade itself.
func Serve(hub *Hub, frontendOrigin string) gin.HandlerFunc {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "" || origin == frontendOrigin
		},
	}

	return func(c *gin.Context) {
		pollID := c.Param("id")

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		msgCh, unsubscribe := hub.Subscribe(pollID)
		defer unsubscribe()

		// Detect client disconnects (reads are discarded; this is a
		// push-only stream) by running a read loop that exits on error.
		closed := make(chan struct{})
		go func() {
			defer close(closed)
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

		for {
			select {
			case <-closed:
				return
			case payload, ok := <-msgCh:
				if !ok {
					return
				}
				if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
					log.Printf("[ws] write error poll=%s: %v", pollID, err)
					return
				}
			}
		}
	}
}
