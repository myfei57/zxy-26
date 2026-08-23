package yield

import "path/filepath"

// WriteReport persists the daily report content file for one date.
func (s *Service) WriteReport(date string) error {
	total, count, err := s.sumDay(date)
	if err != nil {
		return err
	}
	report := Report{
		Date:      date,
		Status:    ReportPending,
		TotalWh:   total,
		SlotCount: count,
	}
	return s.store.Write(s.paths.ReportFile(date), report)
}

func (s *Service) sumDay(date string) (float64, int, error) {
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
				total += point.EnergyWh
				count++
			}
		}
	}
	return total, count, nil
}
