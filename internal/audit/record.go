package audit

import (
	"fmt"
	"path/filepath"
	"time"
)

// RecordSuccess records a successful sample only after the reading has become
// durable.
func (s *Service) RecordSuccess(sampleID string, durable func() error) error {
	if err := durable(); err != nil {
		return err
	}
	_, err := s.append(Event{
		Kind:     "sample-success",
		TargetID: sampleID,
		At:       s.now().UTC().Format(time.RFC3339),
	})
	return err
}

// RecordFailure records a failed sample.
func (s *Service) RecordFailure(sampleID, detail string) error {
	_, err := s.append(Event{
		Kind:     "sample-failure",
		TargetID: sampleID,
		Detail:   detail,
		At:       s.now().UTC().Format(time.RFC3339),
	})
	return err
}

func (s *Service) append(event Event) (int, error) {
	names, err := s.store.List(s.paths.AuditDir())
	if err != nil {
		return 0, err
	}
	seq := len(names) + 1
	event.Seq = seq
	if err := s.store.Write(s.paths.AuditFile(seq), event); err != nil {
		return 0, err
	}
	return seq, nil
}

// Count returns the number of durable audit events.
func (s *Service) Count() (int, error) {
	names, err := s.store.List(s.paths.AuditDir())
	if err != nil {
		return 0, err
	}
	return len(names), nil
}

// PathOf returns the on-disk path of one audit event, used by the console when
// explaining where evidence is stored.
func (s *Service) PathOf(seq int) string {
	return filepath.Dir(s.paths.AuditFile(seq))
}

// SampleID builds the stable audit target id of one sampling slot.
func SampleID(stringID, date, slot string) string {
	return fmt.Sprintf("%s/%s/%s", stringID, date, slot)
}
