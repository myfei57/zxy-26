package notify

import (
	"path/filepath"
	"strconv"
	"time"

	"pvstation/internal/store"
)

// Attempt is one durable push attempt of an alarm to a channel.
type Attempt struct {
	Seq         int    `json:"seq"`
	AlarmID     string `json:"alarm_id"`
	ChannelID   string `json:"channel_id"`
	Result      string `json:"result"`
	DeliveredAt string `json:"delivered_at"`
}

// AttemptStore persists push attempts under each alarm directory.
type AttemptStore struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewAttemptStore builds the attempt store.
func NewAttemptStore(s store.Store, paths store.Paths) *AttemptStore {
	return &AttemptStore{store: s, paths: paths, now: time.Now}
}

// Record writes the next push attempt for an alarm and returns its sequence.
func (a *AttemptStore) Record(alarmID, channelID string) (int, error) {
	names, err := a.store.List(a.paths.PushDir(alarmID))
	if err != nil {
		return 0, err
	}
	seq := len(names) + 1
	attempt := Attempt{
		Seq:         seq,
		AlarmID:     alarmID,
		ChannelID:   channelID,
		Result:      "delivered",
		DeliveredAt: a.now().UTC().Format(time.RFC3339),
	}
	if err := a.store.Write(a.paths.PushFile(alarmID, strconv.Itoa(seq)), attempt); err != nil {
		return 0, err
	}
	return seq, nil
}

// Count returns the number of durable push attempts of one alarm.
func (a *AttemptStore) Count(alarmID string) (int, error) {
	names, err := a.store.List(a.paths.PushDir(alarmID))
	if err != nil {
		return 0, err
	}
	return len(names), nil
}

// Attempts returns every push attempt of one alarm in order.
func (a *AttemptStore) Attempts(alarmID string) ([]Attempt, error) {
	names, err := a.store.List(a.paths.PushDir(alarmID))
	if err != nil {
		return nil, err
	}
	out := make([]Attempt, 0, len(names))
	for _, name := range names {
		var attempt Attempt
		if err := a.store.Read(filepath.Join(a.paths.PushDir(alarmID), name), &attempt); err != nil {
			return nil, err
		}
		out = append(out, attempt)
	}
	return out, nil
}
