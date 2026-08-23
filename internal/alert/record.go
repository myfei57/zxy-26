package alert

import (
	"path/filepath"

	"pvstation/internal/notify"
)

// List returns every alarm record.
func (s *Service) List() ([]Alarm, error) {
	names, err := s.store.List(s.paths.AlarmsDir())
	if err != nil {
		return nil, err
	}
	out := make([]Alarm, 0, len(names))
	for _, name := range names {
		if filepath.Ext(name) != ".json" {
			continue
		}
		var alarm Alarm
		if err := s.store.Read(filepath.Join(s.paths.AlarmsDir(), name), &alarm); err != nil {
			return nil, err
		}
		out = append(out, alarm)
	}
	return out, nil
}

// Get returns one alarm by id.
func (s *Service) Get(id string) (Alarm, error) {
	var alarm Alarm
	if err := s.store.Read(s.paths.AlarmFile(id), &alarm); err != nil {
		return Alarm{}, err
	}
	return alarm, nil
}

// Pushed returns the alarms that have at least one durable push attempt.
func (s *Service) Pushed() ([]Alarm, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	var out []Alarm
	for _, alarm := range all {
		count, err := s.attempts.Count(alarm.ID)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			out = append(out, alarm)
		}
	}
	return out, nil
}

// Acked reports whether one alarm already has a durable acknowledgment.
func (s *Service) Acked(id string) (bool, error) {
	return s.store.Exists(s.paths.AlarmAckFile(id)), nil
}

// PushAttempts returns the durable push attempts of one alarm.
func (s *Service) PushAttempts(id string) ([]notify.Attempt, error) {
	return s.attempts.Attempts(id)
}
