package yield

import (
	"path/filepath"
	"sort"
	"strings"
)

// Slots returns the sampled slot names of one string on a date in ascending
// order.
func (s *Service) Slots(arrayID, stringID, date string) ([]string, error) {
	dir := filepath.Join(s.paths.YieldDir(arrayID, stringID), date)
	names, err := s.store.List(dir)
	if err != nil {
		return nil, err
	}
	slots := make([]string, 0, len(names))
	for _, name := range names {
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		var rec Reading
		if err := s.store.Read(filepath.Join(dir, name), &rec); err != nil {
			return nil, err
		}
		slots = append(slots, rec.Slot)
	}
	sort.Strings(slots)
	return slots, nil
}

// Curve returns the yield readings of one string on a date in slot order.
func (s *Service) Curve(arrayID, stringID, date string) ([]Reading, error) {
	slots, err := s.Slots(arrayID, stringID, date)
	if err != nil {
		return nil, err
	}
	out := make([]Reading, 0, len(slots))
	for _, slot := range slots {
		var rec Reading
		if err := s.store.Read(s.paths.YieldReadingFile(arrayID, stringID, date, slot), &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}
