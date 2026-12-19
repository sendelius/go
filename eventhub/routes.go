package eventhub

import "github.com/sendelius/go/server"

func registerRoutes(srv *server.Service, handler *Handler) {
	srv.WebSocketRoute("GET /v1/events", handler.Connect)
}
