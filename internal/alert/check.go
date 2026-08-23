package alert

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pvstation/internal/notify"
	"pvstation/internal/store"
)

// Reading is one inverter measurement submitted to the threshold check.
type Reading struct {
	InverterID string  `json:"inverter_id"`
	VoltageV   float64 `json:"voltage_v"`
	TempC      float64 `json:"temp_c"`
	At         string  `json:"at"`
}

// Service evaluates inverter readings against the rules and manages alarm
// push and acknowledgment.
type Service struct {
	store    store.Store
	paths    store.Paths
	rules    *RuleService
	notify   *notify.Dispatcher
	attempts *notify.AttemptStore
	now      func() time.Time
}

// NewService builds an alarm service over one rule service and dispatcher.
func NewService(s store.Store, paths store.Paths, rules *RuleService, dispatcher *notify.Dispatcher) *Service {
	return &Service{
		store:    s,
		paths:    paths,
		rules:    rules,
		notify:   dispatcher,
		attempts: notify.NewAttemptStore(s, paths),
		now:      time.Now,
	}
}

// Check evaluates one inverter reading against the currently effective rule
// and creates an alarm when a limit is exceeded. The effective threshold is
// read fresh on every call so that a newly published version takes effect
// immediately, instead of being judged against the snapshot held at startup.
func (s *Service) Check(rec Reading) (*Alarm, error) {
	rule, err := s.rules.Current("overvoltage")
	if err != nil {
		if err == store.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	if rec.VoltageV <= rule.MaxVoltageV && rec.TempC <= rule.MaxTempC {
		return nil, nil
	}
	if rec.InverterID == "" || rec.At == "" {
		return nil, fmt.Errorf("reading is missing identity fields")
	}
	alarm := Alarm{
		ID:          uuid.NewString(),
		InverterID:  rec.InverterID,
		Kind:        "overvoltage",
		State:       StateTriggered,
		VoltageV:    rec.VoltageV,
		TempC:       rec.TempC,
		TriggeredAt: rec.At,
	}
	if err := s.store.Write(s.paths.AlarmFile(alarm.ID), alarm); err != nil {
		return nil, err
	}
	return &alarm, nil
}
