package diagnostics

import (
	"net/http"

	"github.com/sendelius/go/infrastructure"
)

type Handler struct {
	infrastructure.Handler
	service *Service
}

func newHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	h.Response.Success(w, r, h.service.Snapshot())
}
