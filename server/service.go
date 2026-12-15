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
	s.registerRoute(pattern, "public", func(w http.ResponseWriter, req *http.Request) {
		if s.checkRequest != nil {
			ctx, err := s.checkRequest(w, req)
			if err == nil && ctx != nil {
				req = req.WithContext(ctx)
			}
		}

		handler.ServeHTTP(w, req)
	})
}

func (s *Service) ProtectedRoute(pattern string, handler http.HandlerFunc) {
	s.registerRoute(pattern, "protected", func(w http.ResponseWriter, req *http.Request) {
		if s.checkRequest == nil {
			response.Error(w, req, apperrors.New(ErrorSessionCheckerInvalid, "проверка сессии не настроена").Build(), http.StatusInternalServerError)
			return
		}
		ctx, err := s.checkRequest(w, req)
		if err != nil {
			response.Error(w, req, err, http.StatusUnauthorized)
			return
		}
		if ctx == nil {
			response.Error(w, req, apperrors.New(ErrorSessionInvalid, "требуется авторизация").Build(), http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, req.WithContext(ctx))
	})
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
