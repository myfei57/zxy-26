package quota

// Consume advances the used counter after a reading has been written.
func (svc *Service) Consume(stringID string) error {
	quota, err := svc.Get(stringID)
	if err != nil {
		return err
	}
	quota.Used++
	return svc.store.Write(svc.paths.QuotaFile(stringID), quota)
}
