package server

import (
	"context"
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
	endpoints    []map[string]any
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

func (s *Service) PublicRoute(pattern string, handler http.HandlerFunc) {
	s.registerRoute(pattern, "public", s.publicHandler(handler))
}

func (s *Service) ProtectedRoute(pattern string, handler http.HandlerFunc) {
	s.registerRoute(pattern, "protected", s.protectedHandler(handler, nil))
}

func (s *Service) WebSocketRoute(pattern string, handler WebSocketHandler) {
	s.registerRoute(pattern, "protected", s.protectedHandler(nil, handler))
}

func (s *Service) GetEndpoints() []map[string]any {
	s.endpointsMu.RLock()
	defer s.endpointsMu.RUnlock()

	result := make([]map[string]any, len(s.endpoints))
	copy(result, s.endpoints)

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

func (s *Service) registerRoute(
	pattern string,
	access string,
	handler http.HandlerFunc,
) {
	method, path, ok := strings.Cut(pattern, " ")
	if !ok {
		method = "ANY"
		path = pattern
	}

	s.mux.HandleFunc(pattern, withParams(pattern, handler))

	s.endpointsMu.Lock()
	s.endpoints = append(s.endpoints, map[string]any{
		"method": method,
		"path":   path,
		"access": access,
	})
	s.endpointsMu.Unlock()
}
