package inverter

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Register creates one inverter under an existing array.
func (s *Service) Register(arrayID, name string) (Inverter, error) {
	if _, err := s.arrays.Get(arrayID); err != nil {
		return Inverter{}, err
	}
	if name == "" {
		return Inverter{}, fmt.Errorf("inverter name is required")
	}
	inv := Inverter{
		ID:        uuid.NewString(),
		ArrayID:   arrayID,
		Name:      name,
		State:     StateRunning,
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	}
	if err := s.store.Write(s.paths.InverterFile(inv.ID), inv); err != nil {
		return Inverter{}, err
	}
	return inv, nil
}

// Get returns the registration record of one inverter.
func (s *Service) Get(id string) (Inverter, error) {
	var inv Inverter
	if err := s.store.Read(s.paths.InverterFile(id), &inv); err != nil {
		return Inverter{}, err
	}
	return inv, nil
}

// List returns every registered inverter.
func (s *Service) List() ([]Inverter, error) {
	names, err := s.store.List(s.paths.InvertersDir())
	if err != nil {
		return nil, err
	}
	out := make([]Inverter, 0, len(names))
	for _, name := range names {
		var inv Inverter
		if err := s.store.Read(filepath.Join(s.paths.InvertersDir(), name), &inv); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, nil
}
