package yield

import (
	"path/filepath"

	"pvstation/internal/store"
)

// DailyTotal is the aggregated daily yield of one string.
type DailyTotal struct {
	StringID string  `json:"string_id"`
	ArrayID  string  `json:"array_id"`
	Date     string  `json:"date"`
	TotalWh  float64 `json:"total_wh"`
	Slots    int     `json:"slots"`
}

// Aggregate computes the daily yield totals of every string for one date.
func (s *Service) Aggregate(date string) ([]DailyTotal, error) {
	arrays, err := s.store.ListDirs(s.paths.YieldRoot())
	if err != nil {
		return nil, err
	}
	var out []DailyTotal
	for _, arrayID := range arrays {
		stringsDir, err := s.store.ListDirs(filepath.Join(s.paths.YieldRoot(), arrayID))
		if err != nil {
			return nil, err
		}
		for _, stringID := range stringsDir {
			points, err := s.Curve(arrayID, stringID, date)
			if err != nil {
				return nil, err
			}
			if len(points) == 0 {
				continue
			}
			total := DailyTotal{
				StringID: stringID,
				ArrayID:  arrayID,
				Date:     date,
			}
			for _, point := range points {
				total.TotalWh += point.EnergyWh
				total.Slots++
			}
			out = append(out, total)
		}
	}
	if len(out) == 0 {
		return nil, store.ErrNotFound
	}
	return out, nil
}
