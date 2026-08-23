package string

import (
	"fmt"

	"pvstation/internal/store"
)

// SetState flips the live running state of one string.
func (s *Service) SetState(id, state string) error {
	if state != StateOnline && state != StateOffline {
		return fmt.Errorf("invalid string state %q", state)
	}
	pv, err := s.Get(id)
	if err != nil {
		return err
	}
	pv.State = state
	return s.store.Write(s.paths.StringStateFile(id), pv)
}

// Current resolves the live state of one string, falling back to the
// registration record when no state marker exists.
func (s *Service) Current(id string) (PVString, error) {
	var pv PVString
	err := s.store.Read(s.paths.StringStateFile(id), &pv)
	if err == nil {
		return pv, nil
	}
	if err != store.ErrNotFound {
		return PVString{}, err
	}
	return s.Get(id)
}
