package job

import (
	"encoding/json"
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
	ID         string          `db:"id"          json:"id"`
	Type       string          `db:"type"        json:"type"`
	Payload    json.RawMessage `db:"payload"     json:"payload"`
	Status     Status          `db:"status"      json:"status"`
	Priority   int             `db:"priority"    json:"priority"`
	MaxRetries int             `db:"max_retries" json:"max_retries"`
	Retries    int             `db:"retries"     json:"retries"`
	RunAt      time.Time       `db:"run_at"      json:"run_at"`
	CreatedAt  time.Time       `db:"created_at"  json:"created_at"`
	UpdatedAt  time.Time       `db:"updated_at"  json:"updated_at"`
	LastError  *string         `db:"last_error"  json:"last_error"`
}