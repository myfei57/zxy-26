package verifycase

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"pvstation/internal/inverter"
	"pvstation/internal/ns"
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

// TestInverterStateAfterRecordDurable verifies the state marker only moves
// after the operation record has become durable.
func TestInverterStateAfterRecordDurable(t *testing.T) {
	mem := newMemStore()
	paths := store.NewPaths("mem")
	stations := ns.NewStationService(mem, paths)
	arrays := ns.NewArrayService(mem, paths, stations)
	station, err := stations.Register("东区电站", "华东")
	if err != nil {
		t.Fatal(err)
	}
	array, err := arrays.Register(station.ID, "一号方阵", 1000000)
	if err != nil {
		t.Fatal(err)
	}
	inverters := inverter.NewService(mem, paths, arrays)
	inv, err := inverters.Register(array.ID, "三号逆变器")
	if err != nil {
		t.Fatal(err)
	}
	recordStore := failStore{Store: mem, fail: func(path string) bool {
		return strings.Contains(path, filepath.Join("records", "inverters"))
	}}
	buggy := inverter.NewService(recordStore, paths, arrays)
	err = buggy.SetState(inv.ID, inverter.StateOffline, "overvoltage trip")
	if err == nil {
		t.Fatal("expected operation record durability failure")
	}
	current, err := buggy.CurrentState(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != inverter.StateRunning {
		t.Fatalf("state changed before record durable: got %q want %q", current.State, inverter.StateRunning)
	}
	records, err := buggy.Records(inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("operation records found after failed write: %d", len(records))
	}
}
