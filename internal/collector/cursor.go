package collector

import "pvstation/internal/store"

// Cursor is the durable sampling cursor of one string.
type Cursor struct {
	StringID string `json:"string_id"`
	Date     string `json:"date"`
	Slot     string `json:"slot"`
}

// CursorStore persists the sampling cursor of every string.
type CursorStore struct {
	store store.Store
	paths store.Paths
}

// NewCursorStore builds a cursor store over one data store.
func NewCursorStore(s store.Store, paths store.Paths) *CursorStore {
	return &CursorStore{store: s, paths: paths}
}

// Current returns the persisted sampling cursor of one string.
func (c *CursorStore) Current(stringID string) (Cursor, error) {
	var cursor Cursor
	err := c.store.Read(c.paths.ReadingCursorFile(stringID), &cursor)
	if err == store.ErrNotFound {
		return Cursor{StringID: stringID}, nil
	}
	if err != nil {
		return Cursor{}, err
	}
	return cursor, nil
}

func (c *CursorStore) write(cursor Cursor) error {
	return c.store.Write(c.paths.ReadingCursorFile(cursor.StringID), cursor)
}

// AdvanceAfter advances the sampling cursor only after the reading has become
// durable. Persisting the reading first keeps the cursor from ever racing ahead
// of the curve: if durable fails or the process dies before the cursor is
// written, the cursor stays put and the slot is re-collected on the next run
// rather than skipped.
func (c *CursorStore) AdvanceAfter(stringID, date, slot string, durable func() error) error {
	if err := durable(); err != nil {
		return err
	}
	return c.write(Cursor{StringID: stringID, Date: date, Slot: slot})
}
