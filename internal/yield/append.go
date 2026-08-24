package yield

import (
	"fmt"
	"time"
)

// Reading is one durable yield curve point of a string in a 15-minute slot.
type Reading struct {
	StringID string  `json:"string_id"`
	ArrayID  string  `json:"array_id"`
	Date     string  `json:"date"`
	Slot     string  `json:"slot"`
	CurrentA float64 `json:"current_a"`
	VoltageV float64 `json:"voltage_v"`
	EnergyWh float64 `json:"energy_wh"`
	At       string  `json:"at"`
}

// AppendReading durably persists one yield curve point.
func (s *Service) AppendReading(rec Reading) error {
	if rec.StringID == "" || rec.ArrayID == "" || rec.Date == "" || rec.Slot == "" {
		return fmt.Errorf("yield reading is missing identity fields")
	}
	if rec.EnergyWh < 0 {
		return fmt.Errorf("yield energy cannot be negative")
	}
	rec.At = s.now().UTC().Format(time.RFC3339)
	return s.store.Write(s.paths.YieldReadingFile(rec.ArrayID, rec.StringID, rec.Date, rec.Slot), rec)
}
