package system

import "github.com/sendelius/go/server"

func registerRoutes(srv *server.Service, handler *Handler) {
	srv.ProtectedRoute("GET /v1/system/diagnostics", handler.Get)
	srv.ProtectedRoute("GET /v1/system/endpoints", handler.GetEndpoints)
}
