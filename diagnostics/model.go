package diagnostics

import (
	"time"

	"github.com/sendelius/go/scheduler"
)

type Snapshot struct {
	Status        string             `json:"status"`
	StartedAt     time.Time          `json:"started_at"`
	UptimeSeconds int64              `json:"uptime_seconds"`
	CheckedAt     time.Time          `json:"checked_at"`
	Scheduler     scheduler.Snapshot `json:"scheduler"`
}
