package alert

import (
	"time"

	"pvstation/internal/store"
)

// Acknowledge records the operator confirmation of one pushed alarm.
func (s *Service) Acknowledge(id string) error {
	alarm, err := s.Get(id)
	if err != nil {
		return err
	}
	if alarm.State != StatePushed {
		return store.ErrConflict
	}
	marker := map[string]any{
		"alarm_id": id,
		"acked_at": s.now().UTC().Format(time.RFC3339),
	}
	if err := s.store.Write(s.paths.AlarmAckFile(id), marker); err != nil {
		return err
	}
	alarm.State = StateAcknowledged
	alarm.AckedAt = s.now().UTC().Format(time.RFC3339)
	return s.store.Write(s.paths.AlarmFile(alarm.ID), alarm)
}
