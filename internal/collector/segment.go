package collector

import (
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"

	"pvstation/internal/store"
)

// Segment is one batch of yield readings uploaded to the control center.
type Segment struct {
	ID        string   `json:"id"`
	StringID  string   `json:"string_id"`
	ArrayID   string   `json:"array_id"`
	Date      string   `json:"date"`
	Seq       string   `json:"seq"`
	Slots     []string `json:"slots"`
	TotalWh   float64  `json:"total_wh"`
	CreatedAt string   `json:"created_at"`
}

// SegmentService packs durable yield readings into upload segments.
type SegmentService struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewSegmentService builds a segment service over one store.
func NewSegmentService(s store.Store, paths store.Paths) *SegmentService {
	return &SegmentService{store: s, paths: paths, now: time.Now}
}

// Pack builds the next segment of one string for one date.
func (svc *SegmentService) Pack(stringID, arrayID, date string, slots []string, totalWh float64) (Segment, error) {
	names, err := svc.store.List(filepath.Join(svc.paths.SegmentsDir(stringID), date))
	if err != nil {
		return Segment{}, err
	}
	seq := strconv.Itoa(len(names) + 1)
	segment := Segment{
		ID:        uuid.NewString(),
		StringID:  stringID,
		ArrayID:   arrayID,
		Date:      date,
		Seq:       seq,
		Slots:     slots,
		TotalWh:   totalWh,
		CreatedAt: svc.now().UTC().Format(time.RFC3339),
	}
	if err := svc.store.Write(svc.paths.SegmentFile(stringID, date, seq), segment); err != nil {
		return Segment{}, err
	}
	return segment, nil
}

// List returns the segments of one string on one date.
func (svc *SegmentService) List(stringID, date string) ([]Segment, error) {
	dir := filepath.Join(svc.paths.SegmentsDir(stringID), date)
	names, err := svc.store.List(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Segment, 0, len(names))
	for _, name := range names {
		var segment Segment
		if err := svc.store.Read(filepath.Join(dir, name), &segment); err != nil {
			return nil, err
		}
		out = append(out, segment)
	}
	return out, nil
}
