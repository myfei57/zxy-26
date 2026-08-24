package yield

import (
	"time"

	"pvstation/internal/store"
)

// Report status values.
const (
	ReportPending   = "pending"
	ReportGenerated = "generated"
)

// Report is the daily yield report of one date.
type Report struct {
	Date        string  `json:"date"`
	Status      string  `json:"status"`
	TotalWh     float64 `json:"total_wh"`
	SlotCount   int     `json:"slot_count"`
	GeneratedAt string  `json:"generated_at,omitempty"`
}

// BuildDailyReport writes the report file and only then marks the report
// generated. The status is flipped to generated after the content file is
// durably on disk, so a generated status always implies a complete report;
// if writing the file fails the status stays pending and the operator can
// re-run instead of downloading an empty report.
func (s *Service) BuildDailyReport(date string) error {
	if err := s.WriteReport(date); err != nil {
		return err
	}
	return s.markGenerated(date)
}

func (s *Service) markGenerated(date string) error {
	total, count, err := s.sumDay(date)
	if err != nil {
		return err
	}
	report := Report{
		Date:        date,
		Status:      ReportGenerated,
		TotalWh:     total,
		SlotCount:   count,
		GeneratedAt: s.now().UTC().Format(time.RFC3339),
	}
	return s.store.Write(s.paths.ReportStatusFile(date), report)
}

// Content returns the report content file of one date.
func (s *Service) Content(date string) (Report, error) {
	var report Report
	if err := s.store.Read(s.paths.ReportFile(date), &report); err != nil {
		return Report{}, err
	}
	return report, nil
}

// ReportStatus returns the durable generated marker of one date.
func (s *Service) ReportStatus(date string) (string, error) {
	var report Report
	err := s.store.Read(s.paths.ReportStatusFile(date), &report)
	if err == store.ErrNotFound {
		return ReportPending, nil
	}
	if err != nil {
		return "", err
	}
	return report.Status, nil
}
