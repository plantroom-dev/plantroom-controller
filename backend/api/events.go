package api

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeTimeout = 10 * time.Second
	pongTimeout  = 60 * time.Second
	pingInterval = 30 * time.Second
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(_ *http.Request) bool { return true },
}

type event struct {
	Type     string          `json:"type"`
	Snapshot []componentInfo `json:"snapshot,omitempty"`
	Changes  map[string]any  `json:"changes,omitempty"`
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}
	defer conn.Close()

	changes := make(chan map[string]any, 16)
	closed := false
	snapshot, unsubscribe := s.runner.Subscribe(func(c map[string]any) {
		if closed {
			return
		}

		select {
		case changes <- c:
		default:
			closed = true
			close(changes)
		}
	})
	defer unsubscribe()

	if err := conn.WriteJSON(event{Type: "snapshot", Snapshot: componentSnapshotToInfo(snapshot)}); err != nil {
		return
	}

	conn.SetReadDeadline(time.Now().Add(pongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})

	// The reader only exists to notice a disconnect and to keep the connection alive.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()

	for {
		select {
		case <-done:
			return
		case <-ping.C:
			conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case changes, ok := <-changes:
			if !ok {
				// The client fell behind; reconnecting gives it a fresh snapshot.
				return
			}

			conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := conn.WriteJSON(event{Type: "update", Changes: changes}); err != nil {
				return
			}
		}
	}
}
