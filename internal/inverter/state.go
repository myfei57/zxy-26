package inverter

import "pvstation/internal/store"

// CurrentState resolves the live state of one inverter: the state marker when
// present, otherwise the registration record.
func (s *Service) CurrentState(id string) (Inverter, error) {
	var inv Inverter
	err := s.store.Read(s.paths.InverterStateFile(id), &inv)
	if err == nil {
		return inv, nil
	}
	if err != store.ErrNotFound {
		return Inverter{}, err
	}
	return s.Get(id)
}

// SnapshotAll captures the inverter states at one point in time for a
// consistent export view.
func (s *Service) SnapshotAll() ([]Inverter, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Inverter, 0, len(all))
	for _, inv := range all {
		current, err := s.CurrentState(inv.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, current)
	}
	return out, nil
}
