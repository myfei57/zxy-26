package yield

import (
	"path/filepath"
	"strings"
	"time"
)

// HourSummary is the durable hourly aggregation of one date and hour.
type HourSummary struct {
	Date      string  `json:"date"`
	Hour      string  `json:"hour"`
	TotalWh   float64 `json:"total_wh"`
	SlotCount int     `json:"slot_count"`
	BuiltAt   string  `json:"built_at"`
}

// WriteSummary aggregates the durable readings of one hour into a summary file.
func (s *Service) WriteSummary(date, hour string) error {
	total, count, err := s.sumHour(date, hour)
	if err != nil {
		return err
	}
	summary := HourSummary{
		Date:      date,
		Hour:      hour,
		TotalWh:   total,
		SlotCount: count,
		BuiltAt:   s.now().UTC().Format(time.RFC3339),
	}
	return s.store.Write(s.paths.SummaryFile(date, hour), summary)
}

func (s *Service) sumHour(date, hour string) (float64, int, error) {
	var total float64
	count := 0
	arrays, err := s.store.ListDirs(s.paths.YieldRoot())
	if err != nil {
		return 0, 0, err
	}
	for _, arrayID := range arrays {
		stringsDir, err := s.store.ListDirs(filepath.Join(s.paths.YieldRoot(), arrayID))
		if err != nil {
			return 0, 0, err
		}
		for _, stringID := range stringsDir {
			points, err := s.Curve(arrayID, stringID, date)
			if err != nil {
				return 0, 0, err
			}
			for _, point := range points {
				if strings.HasPrefix(point.Slot, hour+":") {
					total += point.EnergyWh
					count++
				}
			}
		}
	}
	return total, count, nil
}
