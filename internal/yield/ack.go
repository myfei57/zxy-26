package yield

import "time"

// Ack is the durable acknowledgment of one uploaded segment.
type Ack struct {
	StringID string `json:"string_id"`
	Date     string `json:"date"`
	Seq      string `json:"seq"`
	AckedAt  string `json:"acked_at"`
}

// AckSegment writes the acknowledgment for one uploaded segment.
func (s *Service) AckSegment(stringID, date, seq string) error {
	ack := Ack{
		StringID: stringID,
		Date:     date,
		Seq:      seq,
		AckedAt:  s.now().UTC().Format(time.RFC3339),
	}
	return s.store.Write(s.paths.AckFile(stringID, date, seq), ack)
}

// Acked reports whether one segment already has a durable acknowledgment.
func (s *Service) Acked(stringID, date, seq string) (bool, error) {
	return s.store.Exists(s.paths.AckFile(stringID, date, seq)), nil
}
