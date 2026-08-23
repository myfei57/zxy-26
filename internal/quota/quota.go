package quota

import (
	"fmt"

	"pvstation/internal/store"
)

// Quota is the durable collection allowance of one PV string.
type Quota struct {
	StringID string `json:"string_id"`
	Limit    int    `json:"limit"`
	Used     int    `json:"used"`
}

// Service manages per-string collection quotas.
type Service struct {
	store store.Store
	paths store.Paths
}

// NewService builds a quota service over one store.
func NewService(s store.Store, paths store.Paths) *Service {
	return &Service{store: s, paths: paths}
}

// Get returns the quota record of one string.
func (svc *Service) Get(stringID string) (Quota, error) {
	var quota Quota
	if err := svc.store.Read(svc.paths.QuotaFile(stringID), &quota); err != nil {
		return Quota{}, err
	}
	return quota, nil
}

// SetLimit installs or replaces the quota limit of one string, preserving the
// already consumed count.
func (svc *Service) SetLimit(stringID string, limit int) error {
	if limit < 0 {
		return fmt.Errorf("quota limit cannot be negative")
	}
	quota := Quota{StringID: stringID, Limit: limit}
	if existing, err := svc.Get(stringID); err == nil {
		quota.Used = existing.Used
	} else if err != store.ErrNotFound {
		return err
	}
	return svc.store.Write(svc.paths.QuotaFile(stringID), quota)
}
