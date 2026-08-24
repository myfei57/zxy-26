package ns

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pvstation/internal/store"
)

// Array models one photovoltaic array (方阵) under a station.
type Array struct {
	ID        string `json:"id"`
	StationID string `json:"station_id"`
	Name      string `json:"name"`
	CapacityW int    `json:"capacity_w"`
	CreatedAt string `json:"created_at"`
}

// ArrayService registers and queries arrays.
type ArrayService struct {
	registry *Registry[Array]
	stations *StationService
	now      func() time.Time
}

// NewArrayService builds an array service bound to a station service.
func NewArrayService(s store.Store, paths store.Paths, stations *StationService) *ArrayService {
	return &ArrayService{
		registry: NewRegistry[Array](s, paths.ArrayRegistry(), "array"),
		stations: stations,
		now:      time.Now,
	}
}

// Register creates one array under an existing station.
func (svc *ArrayService) Register(stationID, name string, capacityW int) (Array, error) {
	if _, err := svc.stations.Get(stationID); err != nil {
		return Array{}, err
	}
	if name == "" || capacityW <= 0 {
		return Array{}, fmt.Errorf("array name and capacity are required")
	}
	array := Array{
		ID:        uuid.NewString(),
		StationID: stationID,
		Name:      name,
		CapacityW: capacityW,
		CreatedAt: svc.now().UTC().Format(time.RFC3339),
	}
	if err := svc.registry.Append(array); err != nil {
		return Array{}, err
	}
	return array, nil
}

// Get returns one array by id.
func (svc *ArrayService) Get(id string) (Array, error) {
	all, err := svc.registry.All()
	if err != nil {
		return Array{}, err
	}
	for _, array := range all {
		if array.ID == id {
			return array, nil
		}
	}
	return Array{}, store.ErrNotFound
}

// List returns all arrays.
func (svc *ArrayService) List() ([]Array, error) {
	return svc.registry.All()
}

// ByStation returns the arrays belonging to one station.
func (svc *ArrayService) ByStation(stationID string) ([]Array, error) {
	all, err := svc.registry.All()
	if err != nil {
		return nil, err
	}
	var out []Array
	for _, array := range all {
		if array.StationID == stationID {
			out = append(out, array)
		}
	}
	return out, nil
}
