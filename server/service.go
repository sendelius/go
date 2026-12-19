package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sendelius/go/apperrors"
	"github.com/sendelius/go/scheduler"
)

type Service struct {
	mux          *http.ServeMux
	checkRequest func(http.ResponseWriter, *http.Request) (context.Context, error)
	endpointsMu  sync.RWMutex
	endpoints    []Endpoint
	startedAt    time.Time
	scheduler    *scheduler.Service
}

func newService(
	mux *http.ServeMux,
	checkRequest func(http.ResponseWriter, *http.Request) (context.Context, error),
	scheduler *scheduler.Service,
) *Service {
	return &Service{
		mux:          mux,
		checkRequest: checkRequest,
		scheduler:    scheduler,
		startedAt:    time.Now(),
	}
}

func (s *Service) PublicRoute(pattern string, handler http.HandlerFunc, endpoint ...Endpoint) {
	s.registerRoute(pattern, EndpointAccessPublic, EndpointTypeHTTP, s.publicHandler(handler), endpoint...)
}

func (s *Service) ProtectedRoute(pattern string, handler http.HandlerFunc, endpoint ...Endpoint) {
	s.registerRoute(pattern, EndpointAccessProtected, EndpointTypeHTTP, s.protectedHandler(handler, nil), endpoint...)
}

func (s *Service) WebSocketRoute(pattern string, handler WebSocketHandler, endpoint ...Endpoint) {
	s.registerRoute(pattern, EndpointAccessProtected, EndpointTypeWebSocket, s.protectedHandler(nil, handler), endpoint...)
}

func (s *Service) GetEndpoints() []Endpoint {
	s.endpointsMu.RLock()
	defer s.endpointsMu.RUnlock()

	result := make([]Endpoint, len(s.endpoints))

	for i, endpoint := range s.endpoints {
		data, err := json.Marshal(endpoint)
		if err == nil {
			_ = json.Unmarshal(data, &result[i])
		} else {
			result[i] = endpoint
		}
	}

	return result
}

func (s *Service) GetStatus() map[string]any {
	now := time.Now()
	result := map[string]any{
		"started_at":     s.startedAt,
		"uptime_seconds": int64(now.Sub(s.startedAt).Seconds()),
	}

	if s.scheduler != nil {
		result["scheduler"] = s.scheduler.Info()
	}

	return result
}

func (s *Service) publicHandler(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.checkRequest != nil {
			ctx, err := s.checkRequest(w, r)
			if err == nil && ctx != nil {
				r = r.WithContext(ctx)
			}
		}
		handler.ServeHTTP(w, r)
	}
}

func (s *Service) protectedHandler(handler http.HandlerFunc, wsHandler WebSocketHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.checkRequest == nil {
			response.Error(w, r, apperrors.New(ErrorSessionCheckerInvalid, "проверка сессии не настроена").Build(), http.StatusInternalServerError)
			return
		}
		ctx, err := s.checkRequest(w, r)
		if err != nil {
			response.Error(w, r, err, http.StatusUnauthorized)
			return
		}
		if ctx == nil {
			response.Error(w, r, apperrors.New(ErrorSessionInvalid, "требуется авторизация").Build(), http.StatusUnauthorized)
			return
		}

		r = r.WithContext(ctx)
		if wsHandler != nil {
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}

			ws := &WebSocket{conn: conn}
			defer ws.Close()
			wsHandler(ws, r)
			return
		}

		handler.ServeHTTP(w, r)
	}
}

func (s *Service) registerRoute(pattern, access, endpointType string, handler http.HandlerFunc, descriptions ...Endpoint) {
	method, path, ok := strings.Cut(pattern, " ")
	if !ok {
		method = "ANY"
		path = pattern
	}

	var endpoint Endpoint
	if len(descriptions) > 0 {
		endpoint = descriptions[0]
	}

	endpoint.Method = method
	endpoint.Path = path
	endpoint.Type = endpointType
	endpoint.Access = access

	if endpoint.Status == "" {
		endpoint.Status = EndpointStatusActive
	}

	for _, segment := range strings.Split(strings.Trim(path, "/"), "/") {
		if len(segment) < 3 || segment[0] != '{' || segment[len(segment)-1] != '}' {
			continue
		}

		name := strings.TrimSuffix(segment[1:len(segment)-1], "...")
		exists := false

		for _, parameter := range endpoint.Parameters {
			if parameter.In == EndpointParameterPath && parameter.Name == name {
				exists = true
				break
			}
		}

		if !exists {
			endpoint.Parameters = append(endpoint.Parameters, EndpointParameter{
				Name:     name,
				In:       EndpointParameterPath,
				Type:     "string",
				Required: true,
			})
		}
	}

	s.mux.HandleFunc(pattern, withParams(pattern, handler))

	s.endpointsMu.Lock()
	s.endpoints = append(s.endpoints, endpoint)
	s.endpointsMu.Unlock()
}
