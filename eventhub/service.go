package eventhub

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sendelius/go/apperrors"
)

const defaultBuffer = 32

type Service struct {
	mu            sync.Mutex
	subscriptions map[string]map[string]*Subscription
	closed        bool
}

type Subscription struct {
	ID     string
	UserID string
	C      <-chan Event
	hub    *Service
	ch     chan Event
	once   sync.Once
}

func newService() *Service {
	return &Service{
		subscriptions: make(map[string]map[string]*Subscription),
	}
}

func (s *Service) Subscribe(userID string, buffer int) (*Subscription, error) {
	if userID == "" {
		return nil, apperrors.New(ErrorInvalidUserID, "требуется идентификатор пользователя").Build()
	}

	if buffer <= 0 {
		buffer = defaultBuffer
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, apperrors.New(ErrorClosed, "сервис закрыт").Build()
	}

	ch := make(chan Event, buffer)

	sub := &Subscription{
		ID:     uuid.NewString(),
		UserID: userID,
		C:      ch,
		hub:    s,
		ch:     ch,
	}

	if s.subscriptions[userID] == nil {
		s.subscriptions[userID] = make(map[string]*Subscription)
	}

	s.subscriptions[userID][sub.ID] = sub

	return sub, nil
}

func (s *Service) Publish(userID string, eventType string, data any) error {
	if userID == "" {
		return apperrors.New(ErrorInvalidUserID, "требуется идентификатор пользователя").Build()
	}

	if eventType == "" {
		return apperrors.New(ErrorInvalidType, "необходимо указать тип события").Build()
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}

	event := Event{
		ID:        uuid.NewString(),
		Type:      eventType,
		CreatedAt: time.Now().UTC(),
		Data:      json.RawMessage(raw),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return apperrors.New(ErrorClosed, "сервис закрыт").Build()
	}

	for id, sub := range s.subscriptions[userID] {
		select {
		case sub.ch <- event:
		default:
			s.closeSubscriptionLocked(sub)
			delete(s.subscriptions[userID], id)
		}
	}

	if len(s.subscriptions[userID]) == 0 {
		delete(s.subscriptions, userID)
	}

	return nil
}

func (sub *Subscription) Close() {
	sub.once.Do(func() {
		sub.hub.unsubscribe(sub)
	})
}

func (s *Service) unsubscribe(sub *Subscription) {
	s.mu.Lock()
	defer s.mu.Unlock()

	subs := s.subscriptions[sub.UserID]
	if _, exists := subs[sub.ID]; !exists {
		return
	}

	s.closeSubscriptionLocked(sub)
	delete(subs, sub.ID)

	if len(subs) == 0 {
		delete(s.subscriptions, sub.UserID)
	}
}

func (s *Service) closeSubscriptionLocked(sub *Subscription) {
	close(sub.ch)
}

func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return
	}

	s.closed = true

	for userID, subs := range s.subscriptions {
		for id, sub := range subs {
			s.closeSubscriptionLocked(sub)
			delete(subs, id)
		}

		delete(s.subscriptions, userID)
	}
}
