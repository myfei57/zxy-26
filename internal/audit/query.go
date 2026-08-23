package audit

import "path/filepath"

// List returns every audit event in ascending sequence order.
func (s *Service) List() ([]Event, error) {
	names, err := s.store.List(s.paths.AuditDir())
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(names))
	for _, name := range names {
		var event Event
		if err := s.store.Read(filepath.Join(s.paths.AuditDir(), name), &event); err != nil {
			return nil, err
		}
		out = append(out, event)
	}
	return out, nil
}

// Recent returns the newest up to n audit events in ascending order.
func (s *Service) Recent(n int) ([]Event, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	if len(all) <= n {
		return all, nil
	}
	return all[len(all)-n:], nil
}
