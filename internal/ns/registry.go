package ns

import "pvstation/internal/store"

// Registry is a durable JSON list file used by station and array namespaces.
type Registry[T any] struct {
	store store.Store
	path  string
	kind  string
}

// NewRegistry opens a registry persisted at path.
func NewRegistry[T any](s store.Store, path, kind string) *Registry[T] {
	return &Registry[T]{store: s, path: path, kind: kind}
}

// All returns every registered item, or an empty slice when none exist.
func (r *Registry[T]) All() ([]T, error) {
	var items []T
	err := r.store.Read(r.path, &items)
	if err == store.ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return items, nil
}

// Append adds one item and persists the full registry.
func (r *Registry[T]) Append(item T) error {
	items, err := r.All()
	if err != nil {
		return err
	}
	items = append(items, item)
	return r.store.Write(r.path, items)
}
