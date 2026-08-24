package yield

import (
	"time"

	"pvstation/internal/store"
)

// Window states of a daily aggregation window.
const (
	WindowOpen   = "open"
	WindowClosed = "closed"
)

// Window tracks whether a daily aggregation window is still open.
type Window struct {
	Date     string `json:"date"`
	Hour     string `json:"hour"`
	Status   string `json:"status"`
	ClosedAt string `json:"closed_at,omitempty"`
}

// CloseWindow closes one hourly window only after its summary is durable.
func (s *Service) CloseWindow(date, hour string) error {
	if err := s.WriteSummary(date, hour); err != nil {
		return err
	}
	return s.markWindowClosed(date, hour)
}

func (s *Service) markWindowClosed(date, hour string) error {
	window := Window{
		Date:     date,
		Hour:     hour,
		Status:   WindowClosed,
		ClosedAt: s.now().UTC().Format(time.RFC3339),
	}
	return s.store.Write(s.paths.WindowFile(date, hour), window)
}

// WindowStatus returns the durable state of one hourly window.
func (s *Service) WindowStatus(date, hour string) (string, error) {
	var window Window
	err := s.store.Read(s.paths.WindowFile(date, hour), &window)
	if err == store.ErrNotFound {
		return WindowOpen, nil
	}
	if err != nil {
		return "", err
	}
	return window.Status, nil
}
