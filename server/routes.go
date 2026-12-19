package server

func registerRoutes(srv *Service, handler *Handler) {
	srv.ProtectedRoute("GET /v1/system/status", handler.GetStatus, Endpoint{
		Title:       "Статус сервера",
		Description: "Возвращает состояние сервера и информацию о запущенных системных модулях.",
		Tags:        []string{"System"},
	})

	srv.ProtectedRoute("GET /v1/system/endpoints", handler.GetEndpoints, Endpoint{
		Title:       "Список методов API",
		Description: "Возвращает полный список зарегистрированных HTTP и WebSocket endpoint с описанием их параметров и возможностей.",
		Tags:        []string{"System"},
	})
}
