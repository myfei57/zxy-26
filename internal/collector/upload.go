package collector

import (
	"pvstation/internal/store"
	"pvstation/internal/yield"
)

// UploadCursor is the durable upload progress of one string.
type UploadCursor struct {
	StringID string `json:"string_id"`
	Date     string `json:"date"`
	LastSeq  string `json:"last_seq"`
}

// UploadCursorStore persists the upload cursor of every string.
type UploadCursorStore struct {
	store store.Store
	paths store.Paths
}

// NewUploadCursorStore builds an upload cursor store.
func NewUploadCursorStore(s store.Store, paths store.Paths) *UploadCursorStore {
	return &UploadCursorStore{store: s, paths: paths}
}

// Current returns the persisted upload cursor of one string.
func (c *UploadCursorStore) Current(stringID string) (UploadCursor, error) {
	var cursor UploadCursor
	err := c.store.Read(c.paths.UploadCursorFile(stringID), &cursor)
	if err == store.ErrNotFound {
		return UploadCursor{StringID: stringID}, nil
	}
	if err != nil {
		return UploadCursor{}, err
	}
	return cursor, nil
}

func (c *UploadCursorStore) write(cursor UploadCursor) error {
	return c.store.Write(c.paths.UploadCursorFile(cursor.StringID), cursor)
}

// AdvanceAfter advances the upload cursor only after the acknowledgment has
// become durable.
func (c *UploadCursorStore) AdvanceAfter(stringID, date, seq string, ack func() error) error {
	if err := ack(); err != nil {
		return err
	}
	return c.write(UploadCursor{StringID: stringID, Date: date, LastSeq: seq})
}

// Uploader sends segments to the control center.
type Uploader struct {
	yield  *yield.Service
	cursor *UploadCursorStore
}

// NewUploader wires an uploader to the acknowledgment and cursor stores.
func NewUploader(yieldSvc *yield.Service, cursor *UploadCursorStore) *Uploader {
	return &Uploader{yield: yieldSvc, cursor: cursor}
}

// Send uploads one segment and advances the cursor only after the control
// center acknowledgment is durable.
func (u *Uploader) Send(seg Segment) error {
	return u.cursor.AdvanceAfter(seg.StringID, seg.Date, seg.Seq, func() error {
		return u.yield.AckSegment(seg.StringID, seg.Date, seg.Seq)
	})
}
