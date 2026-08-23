package store

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// Record is one durable entry of a journal directory.
type Record struct {
	Seq   int             `json:"seq"`
	Kind  string          `json:"kind"`
	Value json.RawMessage `json:"value"`
}

// Journal is a durable sequence of JSON records under one directory. The
// returned sequence number is durable only when Append returns nil.
type Journal struct {
	mu    sync.Mutex
	store Store
	base  string
}

// OpenJournal opens the journal rooted at base.
func OpenJournal(s Store, base string) (*Journal, error) {
	return &Journal{store: s, base: base}, nil
}

// Append writes the next record and returns its sequence number.
func (j *Journal) Append(kind string, payload any) (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	names, err := j.store.List(j.base)
	if err != nil {
		return 0, err
	}
	value, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	seq := len(names) + 1
	record := Record{Seq: seq, Kind: kind, Value: value}
	if err := j.store.Write(filepath.Join(j.base, strconv.Itoa(seq)+".json"), record); err != nil {
		return 0, err
	}
	return seq, nil
}

// ReadAll decodes every record in sequence order.
func (j *Journal) ReadAll() ([]Record, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	names, err := j.store.List(j.base)
	if err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(names))
	for _, name := range names {
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		var record Record
		if err := j.store.Read(filepath.Join(j.base, name), &record); err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, nil
}
