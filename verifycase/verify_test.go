package verifycase

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"pvstation/internal/alert"
	"pvstation/internal/notify"
	"pvstation/internal/store"
)

type memStore struct {
	mu    sync.Mutex
	files map[string][]byte
}

func newMemStore() *memStore {
	return &memStore{files: make(map[string][]byte)}
}

func (m *memStore) Read(path string, v any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[path]
	if !ok {
		return store.ErrNotFound
	}
	return json.Unmarshal(data, v)
}

func (m *memStore) Write(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[path] = append(data, '\n')
	return nil
}

func (m *memStore) Append(path string, line []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[path] = append(m.files[path], append(line, '\n')...)
	return nil
}

func (m *memStore) Exists(path string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.files[path]
	return ok
}

func (m *memStore) List(dir string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clean := filepath.Clean(dir)
	var names []string
	for path := range m.files {
		if filepath.Dir(path) == clean {
			names = append(names, filepath.Base(path))
		}
	}
	sort.Strings(names)
	return names, nil
}

func (m *memStore) ListDirs(dir string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clean := filepath.Clean(dir)
	seen := map[string]bool{}
	for path := range m.files {
		parent := filepath.Dir(path)
		if parent == clean || !strings.HasPrefix(parent, clean+string(filepath.Separator)) {
			continue
		}
		rest := strings.TrimPrefix(parent, clean+string(filepath.Separator))
		seen[strings.SplitN(rest, string(filepath.Separator), 2)[0]] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

type failStore struct {
	store.Store
	fail func(path string) bool
}

func (f failStore) Write(path string, v any) error {
	if f.fail(path) {
		return fmt.Errorf("simulated durability failure: %s", path)
	}
	return f.Store.Write(path, v)
}

// TestAlarmRetrySkipsAcknowledged verifies the retry path does not push an
// alarm whose acknowledgment is already recorded.
func TestAlarmRetrySkipsAcknowledged(t *testing.T) {
	mem := newMemStore()
	paths := store.NewPaths("mem")
	rules := alert.NewRuleService(mem, paths)
	if _, err := rules.Publish(800, 60); err != nil {
		t.Fatal(err)
	}
	channels := notify.NewChannelService(mem, paths)
	if _, err := channels.Register("sms", "+8613800000000", true); err != nil {
		t.Fatal(err)
	}
	dispatcher := notify.NewDispatcher(mem, paths, channels)
	svc := alert.NewService(mem, paths, rules, dispatcher)
	alarm, err := svc.Check(alert.Reading{
		InverterID: "inv1",
		VoltageV:   850,
		TempC:      40,
		At:         "2026-08-23T15:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if alarm == nil {
		t.Fatal("expected overvoltage alarm")
	}
	if err := svc.Push(*alarm); err != nil {
		t.Fatal(err)
	}
	if err := svc.Acknowledge(alarm.ID); err != nil {
		t.Fatal(err)
	}
	retried, err := svc.RetryPending()
	if err != nil {
		t.Fatal(err)
	}
	if retried != 0 {
		t.Fatalf("retried %d acknowledged alarms", retried)
	}
	attempts, err := dispatcher.Attempts(alarm.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 1 {
		t.Fatalf("acknowledged alarm pushed %d times", len(attempts))
	}
}
