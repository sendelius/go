package server

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sendelius/go/env"
)

type WebSocket struct {
	conn    *websocket.Conn
	writeMu sync.Mutex
}

type WebSocketHandler func(*WebSocket, *http.Request)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     checkWebSocketOrigin,
}

func checkWebSocketOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	if parsed.Host == r.Host {
		return true
	}

	for _, allowed := range env.Array("CORS_ORIGINS", ",") {
		if strings.TrimSpace(allowed) == origin {
			return true
		}
	}

	return false
}

func (ws *WebSocket) ReadJSON(value any) error {
	return ws.conn.ReadJSON(value)
}

func (ws *WebSocket) WriteJSON(value any) error {
	ws.writeMu.Lock()
	defer ws.writeMu.Unlock()

	return ws.conn.WriteJSON(value)
}

func (ws *WebSocket) SetReadLimit(limit int64) {
	ws.conn.SetReadLimit(limit)
}

func (ws *WebSocket) SetReadDeadline(deadline time.Time) error {
	return ws.conn.SetReadDeadline(deadline)
}

func (ws *WebSocket) SetWriteDeadline(deadline time.Time) error {
	return ws.conn.SetWriteDeadline(deadline)
}

func (ws *WebSocket) SetPongHandler(handler func(string) error) {
	ws.conn.SetPongHandler(handler)
}

func (ws *WebSocket) WritePing() error {
	ws.writeMu.Lock()
	defer ws.writeMu.Unlock()

	return ws.conn.WriteControl(
		websocket.PingMessage,
		nil,
		time.Now().Add(10*time.Second),
	)
}

func (ws *WebSocket) Close() error {
	return ws.conn.Close()
}
