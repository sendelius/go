package scheduler

import (
	"context"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/sendelius/go/apperrors"
)

type Handler func(ctx context.Context) error

type Service struct {
	mu sync.RWMutex

	tasks map[string]*task

	started   bool
	running   bool
	startedAt *time.Time
	lastRunAt *time.Time

	cancel context.CancelFunc
	done   chan struct{}
}

type task struct {
	name     string
	interval time.Duration
	handler  Handler

	mu sync.RWMutex

	lastRunAt     *time.Time
	totalDuration int64
	totalRuns     uint64
	minDuration   int64
	maxDuration   int64
}

func newService() *Service {
	return &Service{
		tasks: make(map[string]*task),
		done:  make(chan struct{}),
	}
}

func (s *Service) Register(name string, interval time.Duration, handler Handler) error {
	if name == "" || interval <= 0 || handler == nil {
		return apperrors.New(ErrorInvalidTask, "недопустимая задача").Build()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return apperrors.New(ErrorAlreadyStarted, "планировщик уже запущен").Build()
	}

	if _, exists := s.tasks[name]; exists {
		return apperrors.New(ErrorTaskAlreadyRegistered, fmt.Sprintf("задача %s уже зарегистрирована", name)).Build()
	}

	s.tasks[name] = &task{
		name:     name,
		interval: interval,
		handler:  handler,
	}

	return nil
}

func (s *Service) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	s.mu.Lock()

	if s.started {
		s.mu.Unlock()
		return apperrors.New(ErrorAlreadyStarted, "планировщик уже запущен").Build()
	}

	s.started = true
	s.running = true

	s.startedAt = new(time.Now())

	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel

	tasks := make([]*task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].name < tasks[j].name
	})

	s.mu.Unlock()

	var wg sync.WaitGroup

	for _, t := range tasks {
		wg.Add(1)

		go func(t *task) {
			defer wg.Done()
			s.runTask(ctx, t)
		}(t)
	}

	go func() {
		wg.Wait()
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
		close(s.done)
	}()

	return nil
}

func (s *Service) Stop() {
	s.mu.RLock()
	started := s.started
	cancel := s.cancel
	done := s.done
	s.mu.RUnlock()

	if !started || cancel == nil {
		return
	}

	cancel()
	<-done
}

func (s *Service) Info() map[string]any {
	s.mu.RLock()

	result := map[string]any{
		"running":    s.running,
		"started_at": cloneTime(s.startedAt),
		"lastrun_at": cloneTime(s.lastRunAt),
		"tasks":      make([]map[string]any, 0, len(s.tasks)),
	}

	tasks := make([]*task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}

	s.mu.RUnlock()

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].name < tasks[j].name
	})

	items := make([]map[string]any, 0, len(tasks))

	for _, t := range tasks {
		t.mu.RLock()

		item := map[string]any{
			"name":       t.name,
			"lastrun_at": cloneTime(t.lastRunAt),
		}

		if t.totalRuns > 0 {
			item["min"] = time.Duration(t.minDuration).Milliseconds()
			item["max"] = time.Duration(t.maxDuration).Milliseconds()
			item["avg"] = time.Duration(t.totalDuration / int64(t.totalRuns)).Milliseconds()
		}

		t.mu.RUnlock()

		items = append(items, item)
	}

	result["tasks"] = items

	return result
}

func (s *Service) runTask(ctx context.Context, t *task) {
	for {
		if ctx.Err() != nil {
			return
		}

		s.execute(ctx, t)

		timer := time.NewTimer(t.interval)

		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return
		case <-timer.C:
		}
	}
}

func (s *Service) execute(ctx context.Context, t *task) {
	startedAt := time.Now()

	err := callHandler(ctx, t.handler)

	duration := time.Since(startedAt).Nanoseconds()

	t.mu.Lock()

	t.lastRunAt = &startedAt
	t.totalRuns++
	t.totalDuration += duration

	if t.totalRuns == 1 || duration < t.minDuration {
		t.minDuration = duration
	}

	if duration > t.maxDuration {
		t.maxDuration = duration
	}

	t.mu.Unlock()

	s.mu.Lock()
	s.lastRunAt = new(time.Now())
	s.mu.Unlock()

	if err != nil {
		log.Printf("планировщик: задача %q завершилась с ошибкой: %v", t.name, err)
	}
}
