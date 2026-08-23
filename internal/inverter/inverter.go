package inverter

import (
	"time"

	"pvstation/internal/ns"
	"pvstation/internal/store"
)

// State values of an inverter.
const (
	StateRunning = "running"
	StateFault   = "fault"
	StateOffline = "offline"
)

// Inverter is one inverter under an array.
type Inverter struct {
	ID        string  `json:"id"`
	ArrayID   string  `json:"array_id"`
	Name      string  `json:"name"`
	State     string  `json:"state"`
	VoltageV  float64 `json:"voltage_v"`
	TempC     float64 `json:"temp_c"`
	CreatedAt string  `json:"created_at"`
}

// Service manages inverter registration, state and operation records.
type Service struct {
	store  store.Store
	paths  store.Paths
	arrays *ns.ArrayService
	now    func() time.Time
}

// NewService builds an inverter service.
func NewService(s store.Store, paths store.Paths, arrays *ns.ArrayService) *Service {
	return &Service{store: s, paths: paths, arrays: arrays, now: time.Now}
}
