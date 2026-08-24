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
	store      store.Store
	paths      store.Paths
	rules      *RuleService
	notify     *notify.Dispatcher
	attempts   *notify.AttemptStore
	cachedRule Rule
	now        func() time.Time
}

// NewService builds an alarm service over one rule service and dispatcher.
func NewService(s store.Store, paths store.Paths, rules *RuleService, dispatcher *notify.Dispatcher) *Service {
	svc := &Service{
		store:    s,
		paths:    paths,
		rules:    rules,
		notify:   dispatcher,
		attempts: notify.NewAttemptStore(s, paths),
		now:      time.Now,
	}
	svc.cachedRule, _ = rules.Current("overvoltage")
	return svc
}

// Check evaluates one inverter reading against the rule snapshot captured at
// service startup and creates an alarm when a limit is exceeded.
func (s *Service) Check(rec Reading) (*Alarm, error) {
	rule := s.cachedRule
	if rule.ID == "" {
		return nil, nil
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
