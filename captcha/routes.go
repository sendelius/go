package captcha

import "github.com/sendelius/go/server"

func registerRoutes(srv *server.Service, handler *Handler) {
	srv.PublicRoute("GET /v1/captcha/challenge", handler.Challenge, server.Endpoint{
		Title:       "Создание CAPTCHA",
		Description: "Создаёт новое CAPTCHA-задание для подтверждения действий пользователя. Задание действительно в течение 15 минут.",
		Tags:        []string{"Captcha"},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "CAPTCHA-задание успешно создано.", Fields: []server.EndpointField{
				{Name: "id", Type: "string", Required: true, Description: "Идентификатор задания."},
				{Name: "challenge", Type: "string", Required: true, Description: "Строка задания для вычисления решения."},
			}},
		},
	})

	srv.PublicRoute("POST /v1/captcha/verify", handler.Verify, server.Endpoint{
		Title:       "Проверка CAPTCHA",
		Description: "Проверяет решение CAPTCHA и возвращает одноразовый токен, подтверждающий успешное прохождение проверки.",
		Tags:        []string{"Captcha"},
		Request: &server.EndpointBody{
			Required:    true,
			ContentType: "application/json",
			Fields: []server.EndpointField{
				{Name: "id", Type: "string", Required: true, Description: "Идентификатор CAPTCHA-задания."},
				{Name: "nonce", Type: "integer", Required: true, Description: "Числовое значение решения CAPTCHA."},
			},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "CAPTCHA успешно пройдена.", Fields: []server.EndpointField{
				{Name: "token", Type: "string", Required: true, Description: "Одноразовый токен подтверждения."},
			}},
			{Status: 400, Description: "Некорректные данные или неверное решение CAPTCHA."},
		},
	})
}
