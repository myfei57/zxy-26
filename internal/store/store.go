package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Store is the persistence surface used by every domain package. Write and
// Append must make the data durable before returning nil.
type Store interface {
	Read(path string, v any) error
	Write(path string, v any) error
	Append(path string, line []byte) error
	Exists(path string) bool
	List(dir string) ([]string, error)
	ListDirs(dir string) ([]string, error)
}

// FileStore persists records under one data root with atomic writes.
type FileStore struct {
	root  string
	paths Paths
}

// Open creates the data root layout and returns a file-backed store.
func Open(root string) (*FileStore, error) {
	fs := &FileStore{root: root, paths: NewPaths(root)}
	for _, dir := range []string{
		"ns", "strings", "inverters", "state/strings", "state/inverters",
		"readings/strings", "yield", "segments", "ack", "cursor/readings",
		"cursor/uploads", "records/inverters", "rules", "alarms", "pushes",
		"audits", "reports", "summaries", "windows", "quota", "notify", "tasks",
	} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			return nil, fmt.Errorf("create data dir %s: %w", dir, err)
		}
	}
	return fs, nil
}

// Root returns the data root directory.
func (f *FileStore) Root() string { return f.root }

// Paths returns the path layout bound to this store.
func (f *FileStore) Paths() Paths { return f.paths }

// Read decodes JSON at path; ErrNotFound is returned when the file is absent.
func (f *FileStore) Read(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrNotFound
		}
		return err
	}
	return json.Unmarshal(data, v)
}

// Write atomically persists JSON at path.
func (f *FileStore) Write(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return f.writeFile(path, append(data, '\n'))
}

func (f *FileStore) writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		os.Remove(tmp)
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		os.Remove(tmp)
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// Append durably appends one line to path, creating the file when needed.
func (f *FileStore) Append(path string, line []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// Exists reports whether path points at an existing file.
func (f *FileStore) Exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// List returns the file names inside dir, sorted ascending.
func (f *FileStore) List(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".tmp") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

// ListDirs returns the subdirectory names inside dir, sorted ascending.
func (f *FileStore) ListDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}
