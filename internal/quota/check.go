package quota

import "pvstation/internal/store"

// Check rejects a new reading when the string quota is exhausted.
func (svc *Service) Check(stringID string) error {
	quota, err := svc.Get(stringID)
	if err != nil {
		return err
	}
	if quota.Used >= quota.Limit {
		return store.ErrQuotaExceeded
	}
	return nil
}
