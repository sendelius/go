package diagnostics

import (
	"time"

	"github.com/sendelius/go/scheduler"
)

type Service struct {
	startedAt time.Time
	scheduler *scheduler.Scheduler
}

func newService(s *scheduler.Scheduler) *Service {
	return &Service{
		startedAt: time.Now(),
		scheduler: s,
	}
}

func (s *Service) Snapshot() *Snapshot {
	now := time.Now()

	result := &Snapshot{
		Status:        "success",
		StartedAt:     s.startedAt,
		UptimeSeconds: int64(now.Sub(s.startedAt).Seconds()),
		CheckedAt:     now,
	}

	if s.scheduler != nil {
		result.Scheduler = s.scheduler.Snapshot()
	}

	return result
}
