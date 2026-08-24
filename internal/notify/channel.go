package notify

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"pvstation/internal/store"
)

// Channel is one notification destination.
type Channel struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Enabled bool   `json:"enabled"`
}

// ChannelService registers and queries notification channels.
type ChannelService struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewChannelService builds a channel service over one store.
func NewChannelService(s store.Store, paths store.Paths) *ChannelService {
	return &ChannelService{store: s, paths: paths, now: time.Now}
}

// Register creates one notification channel.
func (c *ChannelService) Register(kind, target string, enabled bool) (Channel, error) {
	if kind == "" || target == "" {
		return Channel{}, fmt.Errorf("channel kind and target are required")
	}
	channel := Channel{
		ID:      uuid.NewString(),
		Kind:    kind,
		Target:  target,
		Enabled: enabled,
	}
	channels, err := c.List()
	if err != nil {
		return Channel{}, err
	}
	channels = append(channels, channel)
	if err := c.store.Write(c.paths.ChannelFile(), channels); err != nil {
		return Channel{}, err
	}
	return channel, nil
}

// List returns every channel.
func (c *ChannelService) List() ([]Channel, error) {
	var channels []Channel
	err := c.store.Read(c.paths.ChannelFile(), &channels)
	if err == store.ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return channels, nil
}

// Get returns one channel by id.
func (c *ChannelService) Get(id string) (Channel, error) {
	channels, err := c.List()
	if err != nil {
		return Channel{}, err
	}
	for _, channel := range channels {
		if channel.ID == id {
			return channel, nil
		}
	}
	return Channel{}, store.ErrNotFound
}

// FilePath returns the channel registry path, used by the console to describe
// the notification configuration.
func (c *ChannelService) FilePath() string {
	return filepath.Dir(c.paths.ChannelFile())
}
