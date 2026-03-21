package job

import (
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusDead      Status = "dead"
)

type Job struct {
	ID         string    `db:"id"`
	Type       string    `db:"type"`
	Payload    []byte    `db:"payload"`
	Status     Status    `db:"status"`
	Priority   int       `db:"priority"`
	MaxRetries int       `db:"max_retries"`
	Retries    int       `db:"retries"`
	RunAt      time.Time `db:"run_at"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
	LastError  *string   `db:"last_error"`
}