package string

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Register creates one PV string under an existing array.
func (s *Service) Register(arrayID, name string, ratedPowerW int) (PVString, error) {
	if _, err := s.arrays.Get(arrayID); err != nil {
		return PVString{}, err
	}
	if name == "" || ratedPowerW <= 0 {
		return PVString{}, fmt.Errorf("string name and rated power are required")
	}
	pv := PVString{
		ID:          uuid.NewString(),
		ArrayID:     arrayID,
		Name:        name,
		State:       StateOnline,
		RatedPowerW: ratedPowerW,
		CreatedAt:   s.now().UTC().Format(time.RFC3339),
	}
	if err := s.store.Write(s.paths.StringFile(pv.ID), pv); err != nil {
		return PVString{}, err
	}
	return pv, nil
}

// Get returns the registration record of one string.
func (s *Service) Get(id string) (PVString, error) {
	var pv PVString
	if err := s.store.Read(s.paths.StringFile(id), &pv); err != nil {
		return PVString{}, err
	}
	return pv, nil
}

// List returns every registered string.
func (s *Service) List() ([]PVString, error) {
	names, err := s.store.List(s.paths.StringsDir())
	if err != nil {
		return nil, err
	}
	out := make([]PVString, 0, len(names))
	for _, name := range names {
		var pv PVString
		if err := s.store.Read(filepath.Join(s.paths.StringsDir(), name), &pv); err != nil {
			return nil, err
		}
		out = append(out, pv)
	}
	return out, nil
}
