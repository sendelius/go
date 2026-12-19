package server

func registerRoutes(srv *Service, handler *Handler) {
	srv.ProtectedRoute("GET /v1/system/status", handler.GetStatus, Endpoint{
		Title:       "Статус сервера",
		Description: "Возвращает состояние сервера, время его работы и информацию о запущенных системных модулях, включая планировщик.",
		Tags:        []string{"System"},
		Responses: []EndpointResponse{
			{Status: 200, Description: "Статус сервера успешно получен."},
		},
	})

	srv.ProtectedRoute("GET /v1/system/endpoints", handler.GetEndpoints, Endpoint{
		Title:       "Список методов API",
		Description: "Возвращает полный список зарегистрированных HTTP и WebSocket endpoint с описанием параметров, форматов запросов и ответов.",
		Tags:        []string{"System"},
		Responses: []EndpointResponse{
			{Status: 200, Description: "Список методов API успешно получен."},
		},
	})
}
