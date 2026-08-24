package yield

import (
	"time"

	"pvstation/internal/store"
)

// Service manages durable yield readings, aggregation windows and reports.
type Service struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewService builds a yield service over one store.
func NewService(s store.Store, paths store.Paths) *Service {
	return &Service{store: s, paths: paths, now: time.Now}
}
