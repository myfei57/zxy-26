package verifycase

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"pvstation/internal/ns"
	"pvstation/internal/quota"
	pvstring "pvstation/internal/string"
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

// TestStringQuotaRejectsBeforeWrite verifies an over-quota reading is rejected
// before it touches the disk.
func TestStringQuotaRejectsBeforeWrite(t *testing.T) {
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
	quotaSvc := quota.NewService(mem, paths)
	stringsSvc := pvstring.NewService(mem, paths, arrays, quotaSvc)
	pv, err := stringsSvc.Register(array.ID, "一号组串", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := quotaSvc.SetLimit(pv.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := quotaSvc.Consume(pv.ID); err != nil {
		t.Fatal(err)
	}
	err = stringsSvc.AppendReading(pvstring.ReadingRecord{
		StringID: pv.ID,
		Date:     "2026-08-23",
		Slot:     "15:00",
		CurrentA: 6.5,
		VoltageV: 320,
	})
	if err == nil {
		t.Fatal("expected quota rejection")
	}
	if !errors.Is(err, store.ErrQuotaExceeded) {
		t.Fatalf("unexpected error: %v", err)
	}
	if mem.Exists(paths.StringReadingFile(pv.ID, "2026-08-23", "15:00")) {
		t.Fatal("reading landed on disk after quota rejection")
	}
}
