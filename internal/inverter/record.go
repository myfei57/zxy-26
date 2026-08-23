package inverter

import (
	"encoding/json"

	"pvstation/internal/store"
)

// OperationRecord describes one inverter state transition.
type OperationRecord struct {
	InverterID string `json:"inverter_id"`
	From       string `json:"from"`
	To         string `json:"to"`
	Reason     string `json:"reason"`
	At         string `json:"at"`
}

// Records returns the durable operation records of one inverter.
func (s *Service) Records(id string) ([]OperationRecord, error) {
	journal, err := store.OpenJournal(s.store, s.paths.InverterRecordDir(id))
	if err != nil {
		return nil, err
	}
	raw, err := journal.ReadAll()
	if err != nil {
		return nil, err
	}
	out := make([]OperationRecord, 0, len(raw))
	for _, record := range raw {
		var op OperationRecord
		if err := json.Unmarshal(record.Value, &op); err != nil {
			return nil, err
		}
		out = append(out, op)
	}
	return out, nil
}
