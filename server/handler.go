package server

import (
	"net/http"
)

type Handler struct {
	Response Response
	Request  Request
	service  *Service
}

func newHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	h.Response.Success(w, r, map[string]any{
		"server": h.service.GetStatus(),
	})
}

func (h *Handler) GetEndpoints(w http.ResponseWriter, r *http.Request) {
	h.Response.Success(w, r, map[string]any{
		"endpoints": h.service.GetEndpoints(),
	})
}
