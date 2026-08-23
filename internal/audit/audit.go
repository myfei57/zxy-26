package audit

import (
	"time"

	"pvstation/internal/store"
)

// Event is one durable audit event.
type Event struct {
	Seq      int    `json:"seq"`
	Kind     string `json:"kind"`
	TargetID string `json:"target_id"`
	Detail   string `json:"detail"`
	At       string `json:"at"`
}

// Service records and queries audit events.
type Service struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewService builds an audit service over one store.
func NewService(s store.Store, paths store.Paths) *Service {
	return &Service{store: s, paths: paths, now: time.Now}
}
