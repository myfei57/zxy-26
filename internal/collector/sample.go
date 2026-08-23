package collector

import (
	"time"

	"pvstation/internal/audit"
	"pvstation/internal/inverter"
	pvstring "pvstation/internal/string"
	"pvstation/internal/yield"
)

// Sampler collects one reading per task and keeps the sampling cursor in
// sync with the durable yield curve.
type Sampler struct {
	strings  *pvstring.Service
	inverter *inverter.Service
	yield    *yield.Service
	cursor   *CursorStore
	audit    *audit.Service
	now      func() time.Time
}

// NewSampler wires a sampler to its dependencies.
func NewSampler(
	stringsSvc *pvstring.Service,
	inverterSvc *inverter.Service,
	yieldSvc *yield.Service,
	cursor *CursorStore,
	auditSvc *audit.Service,
) *Sampler {
	return &Sampler{
		strings:  stringsSvc,
		inverter: inverterSvc,
		yield:    yieldSvc,
		cursor:   cursor,
		audit:    auditSvc,
		now:      time.Now,
	}
}

// Sample collects one reading of a string at a slot and advances the cursor.
func (s *Sampler) Sample(task Task, date, slot string) error {
	sampleID := audit.SampleID(task.StringID, date, slot)
	err := s.sample(task, date, slot, sampleID)
	if err != nil {
		_ = s.audit.RecordFailure(sampleID, err.Error())
	}
	return err
}

func (s *Sampler) sample(task Task, date, slot, sampleID string) error {
	pv, err := s.strings.Current(task.StringID)
	if err != nil {
		return err
	}
	inv, err := s.inverter.CurrentState(task.InverterID)
	if err != nil {
		return err
	}
	rec := pvstring.ReadingRecord{
		StringID: task.StringID,
		Date:     date,
		Slot:     slot,
		CurrentA: pv.PeakCurrent,
		VoltageV: inv.VoltageV,
	}
	if err := s.strings.AppendReading(rec); err != nil {
		return err
	}
	point := yield.Reading{
		StringID: task.StringID,
		ArrayID:  pv.ArrayID,
		Date:     date,
		Slot:     slot,
		CurrentA: rec.CurrentA,
		VoltageV: rec.VoltageV,
		EnergyWh: rec.CurrentA * rec.VoltageV * 0.25,
	}
	writePoint := func() error { return s.yield.AppendReading(point) }
	return s.cursor.AdvanceAfter(task.StringID, date, slot, func() error {
		return s.audit.RecordSuccess(sampleID, writePoint)
	})
}
