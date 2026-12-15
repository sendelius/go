package system

import (
	"github.com/sendelius/go/scheduler"
	"github.com/sendelius/go/server"
)

type Module struct {
	service *Service
}

func New(s *scheduler.Scheduler) *Module {
	return &Module{
		service: newService(s),
	}
}

func (m *Module) Start(srv *server.Service) {
	handler := newHandler(m.service, srv)
	registerRoutes(srv, handler)
}

func (m *Module) Service() *Service {
	return m.service
}
