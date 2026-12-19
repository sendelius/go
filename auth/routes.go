package auth

import (
	"github.com/sendelius/go/server"
	"github.com/sendelius/go/sessions"
	"github.com/sendelius/go/users"
)

func registerRoutes[
	TUser users.Accessor,
	TSession sessions.Accessor,
](
	srv *server.Service,
	handler *Handler[TUser, TSession],
) {
	srv.PublicRoute("POST /v1/auth/login", handler.Login, server.Endpoint{
		Title:       "Авторизация",
		Description: "Проверяет учётные данные пользователя и создаёт пользовательскую сессию. Токен возвращается в ответе и устанавливается в cookie.",
		Tags:        []string{"Auth"},
		Request: &server.EndpointBody{
			Required:    true,
			ContentType: "application/json",
			Fields: []server.EndpointField{
				{Name: "login", Type: "string", Required: true, Description: "Логин пользователя."},
				{Name: "password", Type: "string", Required: true, Description: "Пароль пользователя."},
				{Name: "captcha", Type: "string", Required: true, Description: "Токен успешно пройденной CAPTCHA."},
			},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Пользователь успешно авторизован.", Fields: []server.EndpointField{
				{Name: "token", Type: "string", Required: true, Description: "Токен пользовательской сессии."},
			}},
			{Status: 400, Description: "Пользователь уже авторизован или запрос содержит некорректные данные."},
			{Status: 401, Description: "Неверные учётные данные или CAPTCHA не пройдена."},
		},
	})

	srv.PublicRoute("POST /v1/auth/registration", handler.Register, server.Endpoint{
		Title:       "Регистрация",
		Description: "Создаёт новую учётную запись пользователя. После успешной регистрации пользователь не авторизуется автоматически.",
		Tags:        []string{"Auth"},
		Request: &server.EndpointBody{
			Required:    true,
			ContentType: "application/json",
			Fields: []server.EndpointField{
				{Name: "name", Type: "string", Required: true, Description: "Имя пользователя."},
				{Name: "email", Type: "string", Required: true, Description: "Адрес электронной почты."},
				{Name: "phone", Type: "string", Required: false, Description: "Номер телефона."},
				{Name: "captcha", Type: "string", Required: true, Description: "Токен успешно пройденной CAPTCHA."},
			},
		},
		Responses: []server.EndpointResponse{
			{Status: 201, Description: "Пользователь успешно зарегистрирован."},
			{Status: 400, Description: "Некорректные данные или CAPTCHA не пройдена."},
		},
	})

	srv.PublicRoute("POST /v1/auth/forgot", handler.Forgot, server.Endpoint{
		Title:       "Восстановление доступа",
		Description: "Принимает адрес электронной почты и проверяет CAPTCHA для запуска процедуры восстановления доступа.",
		Tags:        []string{"Auth"},
		Request: &server.EndpointBody{
			Required:    true,
			ContentType: "application/json",
			Fields: []server.EndpointField{
				{Name: "email", Type: "string", Required: true, Description: "Адрес электронной почты пользователя."},
				{Name: "captcha", Type: "string", Required: true, Description: "Токен успешно пройденной CAPTCHA."},
			},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Запрос на восстановление обработан."},
			{Status: 400, Description: "Некорректные данные или CAPTCHA не пройдена."},
		},
	})

	srv.ProtectedRoute("DELETE /v1/auth/logout", handler.Logout, server.Endpoint{
		Title:       "Выход из системы",
		Description: "Завершает текущую пользовательскую сессию и удаляет cookie с токеном авторизации.",
		Tags:        []string{"Auth"},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Сессия успешно завершена."},
			{Status: 401, Description: "Пользователь не авторизован."},
		},
	})

	srv.ProtectedRoute("GET /v1/auth/me", handler.Me, server.Endpoint{
		Title:       "Текущий пользователь",
		Description: "Возвращает данные пользователя, связанного с текущей авторизованной сессией.",
		Tags:        []string{"Auth"},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Данные пользователя успешно получены.", Fields: []server.EndpointField{
				{Name: "user", Type: "object", Required: true, Description: "Данные текущего пользователя."},
			}},
			{Status: 401, Description: "Пользователь не авторизован."},
			{Status: 404, Description: "Пользователь не найден."},
		},
	})
}
