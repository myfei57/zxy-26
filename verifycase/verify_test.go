package verifycase

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"pvstation/internal/store"
	"pvstation/internal/yield"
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

// TestDailyYieldAfterFileDurable verifies the report is only marked generated
// after the report file has become durable.
func TestDailyYieldAfterFileDurable(t *testing.T) {
	mem := newMemStore()
	paths := store.NewPaths("mem")
	seed := yield.NewService(mem, paths)
	for _, slot := range []string{"15:00", "15:15"} {
		if err := seed.AppendReading(yield.Reading{
			StringID: "s1",
			ArrayID:  "a1",
			Date:     "2026-08-23",
			Slot:     slot,
			EnergyWh: 12.5,
		}); err != nil {
			t.Fatal(err)
		}
	}
	reportStore := failStore{Store: mem, fail: func(path string) bool {
		return strings.HasSuffix(path, filepath.Join("reports", "2026-08-23.json"))
	}}
	buggy := yield.NewService(reportStore, paths)
	err := buggy.BuildDailyReport("2026-08-23")
	if err == nil {
		t.Fatal("expected report file durability failure")
	}
	status, err := buggy.ReportStatus("2026-08-23")
	if err != nil {
		t.Fatal(err)
	}
	if status != yield.ReportPending {
		t.Fatalf("report marked generated before file durable: got %q", status)
	}
}
