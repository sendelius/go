package scheduler

import "context"

type Module struct {
	service *Service
}

func New() *Module {
	return &Module{
		service: newService(),
	}
}

func (m *Module) Start(ctx context.Context) error {
	return m.service.Start(ctx)
}

func (m *Module) Service() *Service {
	return m.service
}

func (m *Module) Close() {
	m.service.Stop()
}
