package string

import (
	"fmt"
	"time"
)

// ReadingRecord is one raw sampling reading of a PV string.
type ReadingRecord struct {
	ID       string  `json:"id"`
	StringID string  `json:"string_id"`
	Date     string  `json:"date"`
	Slot     string  `json:"slot"`
	CurrentA float64 `json:"current_a"`
	VoltageV float64 `json:"voltage_v"`
	At       string  `json:"at"`
}

// AppendReading persists one raw reading only when the string quota allows it.
func (s *Service) AppendReading(rec ReadingRecord) error {
	if rec.StringID == "" || rec.Date == "" || rec.Slot == "" {
		return fmt.Errorf("reading is missing identity fields")
	}
	if err := s.quota.Check(rec.StringID); err != nil {
		return err
	}
	if _, err := s.Get(rec.StringID); err != nil {
		return err
	}
	rec.ID = rec.StringID + "/" + rec.Date + "/" + rec.Slot
	rec.At = s.now().UTC().Format(time.RFC3339)
	if err := s.store.Write(s.paths.StringReadingFile(rec.StringID, rec.Date, rec.Slot), rec); err != nil {
		return err
	}
	return s.quota.Consume(rec.StringID)
}
