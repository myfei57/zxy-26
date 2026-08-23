package store

import "errors"

// Sentinel errors shared by the persistence layer and every domain package.
var (
	ErrNotFound      = errors.New("record not found")
	ErrExists        = errors.New("record already exists")
	ErrConflict      = errors.New("state conflict")
	ErrQuotaExceeded = errors.New("quota exceeded")
	ErrWindowClosed  = errors.New("window already closed")
)
