package sessions

import (
	"github.com/sendelius/go/server"
)

func registerRoutes[
	T Accessor,
](
	srv *server.Service,
	handler *Handler[T],
) {
	srv.ProtectedRoute("POST /v1/sessions/bearer", handler.CreateBearer, server.Endpoint{
		Title:       "Создание Bearer-токена",
		Description: "Создаёт постоянный Bearer-токен для пользователя. Если идентификатор пользователя не указан, используется текущий авторизованный пользователь.",
		Tags:        []string{"Sessions"},
		Request: &server.EndpointBody{
			Required:    true,
			ContentType: "application/json",
			Fields: []server.EndpointField{
				{Name: "user_id", Type: "string", Required: false, Description: "Идентификатор пользователя. По умолчанию используется текущий пользователь."},
				{Name: "comment", Type: "string", Required: false, Description: "Комментарий к токену."},
			},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Bearer-токен успешно создан.", Fields: []server.EndpointField{
				{Name: "token", Type: "string", Required: true, Description: "Секретный Bearer-токен. Отображается только при создании."},
			}},
		},
	})

	srv.ProtectedRoute("PUT /v1/sessions/bearer", handler.UpdateBearer, server.Endpoint{
		Title:       "Обновление Bearer-токена",
		Description: "Генерирует новый токен для существующей Bearer-сессии. Предыдущий токен перестаёт действовать.",
		Tags:        []string{"Sessions"},
		Request: &server.EndpointBody{
			Required:    true,
			ContentType: "application/json",
			Fields: []server.EndpointField{
				{Name: "id", Type: "string", Required: true, Description: "Идентификатор Bearer-сессии."},
				{Name: "comment", Type: "string", Required: false, Description: "Новый комментарий к токену."},
			},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Bearer-токен успешно обновлён.", Fields: []server.EndpointField{
				{Name: "token", Type: "string", Required: true, Description: "Новый секретный Bearer-токен."},
			}},
		},
	})

	srv.ProtectedRoute("GET /v1/sessions", handler.GetList, server.Endpoint{
		Title:       "Список сессий",
		Description: "Возвращает список пользовательских сессий с поддержкой фильтрации, поиска, сортировки и пагинации. Если user_id не указан, возвращаются сессии текущего пользователя.",
		Tags:        []string{"Sessions"},
		Parameters: []server.EndpointParameter{
			{Name: "user_id", In: server.EndpointParameterQuery, Type: "string", Required: false, Description: "Идентификатор пользователя для получения его сессий. По умолчанию используется текущий пользователь."},
			{Name: "page", In: server.EndpointParameterQuery, Type: "integer", Required: false, Description: "Номер страницы.", Default: 1},
			{Name: "limit", In: server.EndpointParameterQuery, Type: "integer", Required: false, Description: "Количество записей на странице. Допустимый диапазон: 1–1000."},
			{Name: "sort.key", In: server.EndpointParameterQuery, Type: "string", Required: false, Description: "Поле сортировки."},
			{Name: "sort.type", In: server.EndpointParameterQuery, Type: "string", Required: false, Description: "Направление сортировки: asc или desc."},
			{Name: "search.key", In: server.EndpointParameterQuery, Type: "string", Required: false, Description: "Поле поиска."},
			{Name: "search.value", In: server.EndpointParameterQuery, Type: "string", Required: false, Description: "Строка поиска."},
			{Name: "filters", In: server.EndpointParameterQuery, Type: "object", Required: false, Description: "Дополнительные фильтры. Поддерживаемые поля: is_bearer, user_id."},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Список сессий успешно получен.", Fields: []server.EndpointField{
				{Name: "sessions", Type: "array", Required: true, Description: "Массив сессий. Поля user_id и user исключаются из ответа."},
				{Name: "total", Type: "integer", Required: true, Description: "Общее количество найденных записей."},
				{Name: "pagination", Type: "object", Required: true, Description: "Информация о пагинации.", Fields: []server.EndpointField{
					{Name: "page", Type: "integer", Required: true, Description: "Текущая страница."},
					{Name: "limit", Type: "integer", Required: true, Description: "Количество записей на странице."},
					{Name: "last", Type: "integer", Required: true, Description: "Последняя страница."},
					{Name: "next", Type: "integer", Required: false, Description: "Следующая страница."},
					{Name: "prev", Type: "integer", Required: false, Description: "Предыдущая страница."},
				}},
			}},
		},
	})

	srv.ProtectedRoute("DELETE /v1/sessions/{id}", handler.Delete, server.Endpoint{
		Title:       "Удаление сессии",
		Description: "Удаляет сессию по её идентификатору.",
		Tags:        []string{"Sessions"},
		Parameters: []server.EndpointParameter{
			{Name: "id", In: server.EndpointParameterPath, Type: "string", Required: true, Description: "Идентификатор сессии."},
		},
		Responses: []server.EndpointResponse{
			{Status: 200, Description: "Сессия успешно удалена."},
		},
	})
}
