package system

import (
	"net/http"
	"time"

	"github.com/sendelius/go/infrastructure"
	"github.com/sendelius/go/server"
)

type Handler struct {
	infrastructure.Handler
	service *Service
	server  *server.Service
}

func newHandler(service *Service, srv *server.Service) *Handler {
	return &Handler{
		service: service,
		server:  srv,
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	h.Response.Success(w, r, h.service.Snapshot())
}

func (h *Handler) GetEndpoints(w http.ResponseWriter, r *http.Request) {
	result := &EndpointsSnapshot{
		CheckedAt: time.Now(),
		Endpoints: h.server.Endpoints(),
	}
	h.Response.Success(w, r, result)
}
