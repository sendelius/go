package server

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/sendelius/go/apperrors"
)

type Endpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Access string `json:"access"`
}

type Service struct {
	mux          *http.ServeMux
	checkRequest func(http.ResponseWriter, *http.Request) (context.Context, error)
	endpointsMu  sync.RWMutex
	endpoints    []Endpoint
}

func newService(
	mux *http.ServeMux,
	checkRequest func(http.ResponseWriter, *http.Request) (context.Context, error),
) *Service {
	return &Service{
		mux:          mux,
		checkRequest: checkRequest,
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
	s.endpoints = append(s.endpoints, Endpoint{
		Method: method,
		Path:   path,
		Access: access,
	})
	s.endpointsMu.Unlock()
}

func (s *Service) Endpoints() []Endpoint {
	s.endpointsMu.RLock()
	defer s.endpointsMu.RUnlock()

	result := make([]Endpoint, len(s.endpoints))
	copy(result, s.endpoints)

	sort.Slice(result, func(i, j int) bool {
		if result[i].Path != result[j].Path {
			return result[i].Path < result[j].Path
		}

		return result[i].Method < result[j].Method
	})

	return result
}
