package string

import (
	"time"

	"pvstation/internal/ns"
	"pvstation/internal/quota"
	"pvstation/internal/store"
)

// State values of a PV string.
const (
	StateOnline  = "online"
	StateOffline = "offline"
)

// PVString is one group string (组串) attached to an array.
type PVString struct {
	ID          string  `json:"id"`
	ArrayID     string  `json:"array_id"`
	Name        string  `json:"name"`
	State       string  `json:"state"`
	RatedPowerW int     `json:"rated_power_w"`
	PeakCurrent float64 `json:"peak_current_a"`
	CreatedAt   string  `json:"created_at"`
}

// Service manages PV string registration, state and raw readings.
type Service struct {
	store store.Store
	paths store.Paths
	arrays *ns.ArrayService
	quota  *quota.Service
	now    func() time.Time
}

// NewService builds a PV string service.
func NewService(s store.Store, paths store.Paths, arrays *ns.ArrayService, quotaSvc *quota.Service) *Service {
	return &Service{
		store:  s,
		paths:  paths,
		arrays: arrays,
		quota:  quotaSvc,
		now:    time.Now,
	}
}
