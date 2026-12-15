package diagnostics

import "github.com/sendelius/go/server"

func registerRoutes(srv *server.Service, handler *Handler) {
	srv.ProtectedRoute("GET /v1/diagnostics", handler.Get)
}
