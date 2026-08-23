package string

import "path/filepath"

// Readings returns the raw readings of one string on a date in slot order.
func (s *Service) Readings(stringID, date string) ([]ReadingRecord, error) {
	dir := filepath.Join(s.paths.StringReadingsDir(stringID), date)
	names, err := s.store.List(dir)
	if err != nil {
		return nil, err
	}
	out := make([]ReadingRecord, 0, len(names))
	for _, name := range names {
		var rec ReadingRecord
		if err := s.store.Read(filepath.Join(dir, name), &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

// LatestReading returns the most recent raw reading of one string on a date.
func (s *Service) LatestReading(stringID, date string) (ReadingRecord, bool, error) {
	readings, err := s.Readings(stringID, date)
	if err != nil {
		return ReadingRecord{}, false, err
	}
	if len(readings) == 0 {
		return ReadingRecord{}, false, nil
	}
	return readings[len(readings)-1], true, nil
}
