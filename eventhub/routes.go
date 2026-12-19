package eventhub

import "github.com/sendelius/go/server"

func registerRoutes(srv *server.Service, handler *Handler) {
	srv.WebSocketRoute("GET /v1/events", handler.Connect, server.Endpoint{
		Title:       "Подключение к событиям",
		Description: "Устанавливает WebSocket-соединение для получения событий текущего пользователя. Соединение требует авторизации. Сервер отправляет события в формате JSON и поддерживает Ping/Pong для контроля активности соединения.",
		Tags:        []string{"Events"},
		Messages: &server.EndpointMessages{
			Outgoing: []server.EndpointMessage{
				{Name: "event", Description: "Событие приложения. Поле type содержит тип события, data — его данные.", Fields: []server.EndpointField{
					{Name: "id", Type: "string", Required: true, Description: "Уникальный идентификатор события."},
					{Name: "type", Type: "string", Required: true, Description: "Тип события."},
					{Name: "created_at", Type: "string", Required: true, Description: "Дата и время создания события в UTC."},
					{Name: "data", Type: "object", Required: true, Description: "Данные события."},
				}},
			},
		},
	})
}
