package scheduler

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sort"
	"sync"
	"time"
)

const (
	maxEvents = 100
)

var (
	ErrAlreadyStarted = errors.New("scheduler: already started")
	ErrInvalidTask    = errors.New("scheduler: invalid task")
)

// Handler выполняет задачу Scheduler.
type Handler func(ctx context.Context) error

// Scheduler управляет периодическим выполнением задач.
type Scheduler struct {
	mu sync.RWMutex

	tasks  map[string]*task
	events []Event

	started   bool
	running   bool
	startedAt *time.Time
	stoppedAt *time.Time

	cancel context.CancelFunc
	done   chan struct{}
}

type task struct {
	name     string
	interval time.Duration
	handler  Handler

	mu   sync.RWMutex
	stat TaskSnapshot

	durationSumNS int64
	minDurationNS int64
	maxDurationNS int64
}

// TaskSnapshot содержит статистику выполнения задачи.
type TaskSnapshot struct {
	Name       string `json:"name"`
	IntervalMS int64  `json:"interval_ms"`

	Running bool `json:"running"`

	LastStartedAt  *time.Time `json:"last_started_at,omitempty"`
	LastFinishedAt *time.Time `json:"last_finished_at,omitempty"`
	LastSuccessAt  *time.Time `json:"last_success_at,omitempty"`
	LastErrorAt    *time.Time `json:"last_error_at,omitempty"`

	TotalRuns  uint64 `json:"total_runs"`
	Successful uint64 `json:"successful"`
	Failed     uint64 `json:"failed"`

	MinDurationMS int64 `json:"min_duration_ms"`
	MaxDurationMS int64 `json:"max_duration_ms"`
	AvgDurationMS int64 `json:"avg_duration_ms"`

	LastError string `json:"last_error,omitempty"`
}

// Event описывает событие Scheduler.
type Event struct {
	Time       time.Time `json:"time"`
	Type       string    `json:"type"`
	Task       string    `json:"task,omitempty"`
	DurationMS int64     `json:"duration_ms,omitempty"`
	Error      string    `json:"error,omitempty"`
}

// Snapshot содержит текущее состояние Scheduler.
type Snapshot struct {
	Running   bool       `json:"running"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	StoppedAt *time.Time `json:"stopped_at,omitempty"`

	Tasks  []TaskSnapshot `json:"tasks"`
	Events []Event        `json:"events"`
}

// New создаёт Scheduler.
func New() *Scheduler {
	return &Scheduler{
		tasks:  make(map[string]*task),
		events: make([]Event, 0, maxEvents),
		done:   make(chan struct{}),
	}
}

// Register регистрирует периодическую задачу.
//
// Задача выполняется сразу после запуска Scheduler,
// последующие запуски происходят через interval после завершения
// предыдущего выполнения.
func (s *Scheduler) Register(
	name string,
	interval time.Duration,
	handler Handler,
) error {
	if name == "" || interval <= 0 || handler == nil {
		return ErrInvalidTask
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return ErrAlreadyStarted
	}

	if _, exists := s.tasks[name]; exists {
		return fmt.Errorf("scheduler: task %q already registered", name)
	}

	s.tasks[name] = &task{
		name:     name,
		interval: interval,
		handler:  handler,
		stat: TaskSnapshot{
			Name:       name,
			IntervalMS: interval.Milliseconds(),
		},
	}

	return nil
}

// Start запускает Scheduler.
//
// Каждая задача выполняется в отдельной горутине.
// Повторный запуск Scheduler не допускается.
func (s *Scheduler) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	s.mu.Lock()

	if s.started {
		s.mu.Unlock()
		return ErrAlreadyStarted
	}

	s.started = true
	s.running = true

	now := time.Now()
	s.startedAt = &now

	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel

	tasks := make([]*task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].name < tasks[j].name
	})

	s.addEventLocked(Event{
		Time: now,
		Type: "scheduler.started",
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

		now := time.Now()

		s.mu.Lock()
		s.running = false
		s.stoppedAt = &now

		s.addEventLocked(Event{
			Time: now,
			Type: "scheduler.stopped",
		})

		s.mu.Unlock()

		close(s.done)
	}()

	return nil
}

// Stop останавливает Scheduler и ожидает завершения выполняющихся задач.
//
// Текущие обработчики получают отменённый context.
// Scheduler ожидает, пока они завершатся.
func (s *Scheduler) Stop() {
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

// Snapshot возвращает копию текущей диагностики Scheduler.
func (s *Scheduler) Snapshot() Snapshot {
	s.mu.RLock()

	result := Snapshot{
		Running:   s.running,
		StartedAt: cloneTime(s.startedAt),
		StoppedAt: cloneTime(s.stoppedAt),
		Tasks:     make([]TaskSnapshot, 0, len(s.tasks)),
		Events:    make([]Event, len(s.events)),
	}

	for _, t := range s.tasks {
		result.Tasks = append(result.Tasks, t.snapshot())
	}

	copy(result.Events, s.events)

	s.mu.RUnlock()

	sort.Slice(result.Tasks, func(i, j int) bool {
		return result.Tasks[i].Name < result.Tasks[j].Name
	})

	return result
}

// runTask выполняет задачу с заданным интервалом.
func (s *Scheduler) runTask(ctx context.Context, t *task) {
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

// execute выполняет один запуск задачи и обновляет статистику.
func (s *Scheduler) execute(ctx context.Context, t *task) {
	startedAt := time.Now()

	t.mu.Lock()
	t.stat.Running = true
	t.stat.LastStartedAt = cloneTime(&startedAt)
	t.mu.Unlock()

	s.addEvent(Event{
		Time: startedAt,
		Type: "task.started",
		Task: t.name,
	})

	err := callHandler(ctx, t.handler)

	finishedAt := time.Now()
	durationNS := finishedAt.Sub(startedAt).Nanoseconds()
	durationMS := time.Duration(durationNS).Milliseconds()

	t.mu.Lock()

	t.stat.Running = false
	t.stat.LastFinishedAt = cloneTime(&finishedAt)
	t.stat.TotalRuns++

	t.durationSumNS += durationNS

	if t.stat.TotalRuns == 1 || durationNS < t.minDurationNS {
		t.minDurationNS = durationNS
	}

	if durationNS > t.maxDurationNS {
		t.maxDurationNS = durationNS
	}

	t.stat.MinDurationMS = time.Duration(t.minDurationNS).Milliseconds()
	t.stat.MaxDurationMS = time.Duration(t.maxDurationNS).Milliseconds()

	t.stat.AvgDurationMS = (t.durationSumNS / int64(t.stat.TotalRuns)) / int64(time.Millisecond)

	if err != nil {
		t.stat.Failed++
		t.stat.LastError = err.Error()
		t.stat.LastErrorAt = cloneTime(&finishedAt)

		t.mu.Unlock()

		s.addEvent(Event{
			Time:       finishedAt,
			Type:       "task.failed",
			Task:       t.name,
			DurationMS: durationMS,
			Error:      err.Error(),
		})

		return
	}

	t.stat.Successful++
	t.stat.LastSuccessAt = cloneTime(&finishedAt)
	t.stat.LastError = ""

	t.mu.Unlock()

	s.addEvent(Event{
		Time:       finishedAt,
		Type:       "task.completed",
		Task:       t.name,
		DurationMS: durationMS,
	})
}

// callHandler защищает Scheduler от panic внутри обработчика.
func callHandler(ctx context.Context, handler Handler) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf(
				"scheduler: task panic: %v\n%s",
				recovered,
				debug.Stack(),
			)
		}
	}()

	return handler(ctx)
}

// addEvent добавляет событие в историю.
func (s *Scheduler) addEvent(event Event) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.addEventLocked(event)
}

// addEventLocked добавляет событие при уже захваченном mutex.
func (s *Scheduler) addEventLocked(event Event) {
	if len(s.events) >= maxEvents {
		copy(s.events, s.events[1:])
		s.events = s.events[:maxEvents-1]
	}

	s.events = append(s.events, event)
}

// snapshot возвращает копию статистики задачи.
func (t *task) snapshot() TaskSnapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return TaskSnapshot{
		Name:           t.stat.Name,
		IntervalMS:     t.stat.IntervalMS,
		Running:        t.stat.Running,
		LastStartedAt:  cloneTime(t.stat.LastStartedAt),
		LastFinishedAt: cloneTime(t.stat.LastFinishedAt),
		LastSuccessAt:  cloneTime(t.stat.LastSuccessAt),
		LastErrorAt:    cloneTime(t.stat.LastErrorAt),
		TotalRuns:      t.stat.TotalRuns,
		Successful:     t.stat.Successful,
		Failed:         t.stat.Failed,
		MinDurationMS:  t.stat.MinDurationMS,
		MaxDurationMS:  t.stat.MaxDurationMS,
		AvgDurationMS:  t.stat.AvgDurationMS,
		LastError:      t.stat.LastError,
	}
}

// cloneTime создаёт независимую копию времени.
func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	result := new(time.Time)
	*result = *value
	return result
}
