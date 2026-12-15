package system

import (
	"time"

	"github.com/sendelius/go/scheduler"
	"github.com/sendelius/go/server"
)

type Snapshot struct {
	Status        string             `json:"status"`
	StartedAt     time.Time          `json:"started_at"`
	UptimeSeconds int64              `json:"uptime_seconds"`
	CheckedAt     time.Time          `json:"checked_at"`
	Scheduler     scheduler.Snapshot `json:"scheduler"`
}

type EndpointsSnapshot struct {
	Status    string            `json:"status"`
	CheckedAt time.Time         `json:"checked_at"`
	Endpoints []server.Endpoint `json:"endpoints"`
}
