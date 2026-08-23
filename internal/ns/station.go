package ns

import (
	"time"

	"github.com/google/uuid"

	"pvstation/internal/store"
)

// Station models one power station namespace.
type Station struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Region    string `json:"region"`
	CreatedAt string `json:"created_at"`
}

// StationService registers and queries power stations.
type StationService struct {
	registry *Registry[Station]
	now      func() time.Time
}

// NewStationService builds a station service over one store.
func NewStationService(s store.Store, paths store.Paths) *StationService {
	return &StationService{
		registry: NewRegistry[Station](s, paths.StationRegistry(), "station"),
		now:      time.Now,
	}
}

// Register creates one power station.
func (svc *StationService) Register(name, region string) (Station, error) {
	if name == "" || region == "" {
		return Station{}, store.ErrConflict
	}
	station := Station{
		ID:        uuid.NewString(),
		Name:      name,
		Region:    region,
		CreatedAt: svc.now().UTC().Format(time.RFC3339),
	}
	if err := svc.registry.Append(station); err != nil {
		return Station{}, err
	}
	return station, nil
}

// Get returns one station by id.
func (svc *StationService) Get(id string) (Station, error) {
	all, err := svc.registry.All()
	if err != nil {
		return Station{}, err
	}
	for _, station := range all {
		if station.ID == id {
			return station, nil
		}
	}
	return Station{}, store.ErrNotFound
}

// List returns all stations.
func (svc *StationService) List() ([]Station, error) {
	return svc.registry.All()
}
