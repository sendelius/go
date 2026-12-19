package eventhub

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/sendelius/go/env"
	"github.com/sendelius/go/server"
	"github.com/sendelius/go/sessions"
)

type Handler struct {
	events *Service
}

func newHandler(events *Service) *Handler {
	return &Handler{events: events}
}

func (h *Handler) Connect(ws *server.WebSocket, r *http.Request) {
	user, ok := sessions.UserFromContext(r.Context())
	if !ok {
		return
	}

	sub, err := h.events.Subscribe(user.ID, 32)
	if err != nil {
		return
	}
	defer sub.Close()

	pongWait := time.Duration(env.Int("EVENTHUB_PONG_WAIT", 60)) * time.Second
	pingPeriod := time.Duration(env.Int("EVENTHUB_PING_PERIOD", 54)) * time.Second
	writeWait := time.Duration(env.Int("EVENTHUB_WRITE_WAIT", 10)) * time.Second

	ws.SetReadLimit(1024)
	_ = ws.SetReadDeadline(time.Now().Add(pongWait))
	ws.SetPongHandler(func(string) error {
		return ws.SetReadDeadline(time.Now().Add(pongWait))
	})

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			var message json.RawMessage
			if err := ws.ReadJSON(&message); err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case event, ok := <-sub.C:
			if !ok {
				return
			}
			_ = ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := ws.WriteJSON(event); err != nil {
				return
			}
		case <-ticker.C:
			if err := ws.WritePing(); err != nil {
				return
			}
		case <-done:
			return
		case <-r.Context().Done():
			return
		}
	}
}
