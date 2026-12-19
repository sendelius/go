package server

func registerRoutes(srv *Service, handler *Handler) {
	srv.ProtectedRoute("GET /v1/system/status", handler.GetStatus)
	srv.ProtectedRoute("GET /v1/system/endpoints", handler.GetEndpoints)
}
