package eventhub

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
