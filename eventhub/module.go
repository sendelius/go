package eventhub

import "github.com/sendelius/go/server"

type Module struct {
	service *Service
}

func New() *Module {
	return &Module{
		service: newService(),
	}
}

func (m *Module) Service() *Service {
	return m.service
}

func (m *Module) Close() {
	m.service.Close()
}

func (m *Module) Start(srv *server.Service) {
	handler := newHandler(m.service)
	registerRoutes(srv, handler)
}
