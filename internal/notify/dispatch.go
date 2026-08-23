package notify

import (
	"fmt"

	"pvstation/internal/store"
)

// Dispatcher delivers alarms to the configured channels and keeps the attempt
// records durable.
type Dispatcher struct {
	channels *ChannelService
	attempts *AttemptStore
}

// NewDispatcher builds a dispatcher over one channel service.
func NewDispatcher(s store.Store, paths store.Paths, channels *ChannelService) *Dispatcher {
	return &Dispatcher{
		channels: channels,
		attempts: NewAttemptStore(s, paths),
	}
}

// Dispatch sends one alarm to one channel and records the attempt.
func (d *Dispatcher) Dispatch(alarmID, channelID string) (Attempt, error) {
	channel, err := d.channels.Get(channelID)
	if err != nil {
		return Attempt{}, err
	}
	if !channel.Enabled {
		return Attempt{}, fmt.Errorf("channel %s is disabled", channel.ID)
	}
	seq, err := d.attempts.Record(alarmID, channelID)
	if err != nil {
		return Attempt{}, err
	}
	attempts, err := d.attempts.Attempts(alarmID)
	if err != nil {
		return Attempt{}, err
	}
	for _, attempt := range attempts {
		if attempt.Seq == seq {
			return attempt, nil
		}
	}
	return Attempt{}, fmt.Errorf("push attempt %d missing after dispatch", seq)
}

// Attempts returns the durable push attempts of one alarm.
func (d *Dispatcher) Attempts(alarmID string) ([]Attempt, error) {
	return d.attempts.Attempts(alarmID)
}

// Channels returns every configured notification channel.
func (d *Dispatcher) Channels() ([]Channel, error) {
	return d.channels.List()
}
