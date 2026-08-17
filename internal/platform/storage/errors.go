package storage

import "errors"

var (
	ErrNoStorage  = errors.New("storage: not configured")
	ErrTooLarge   = errors.New("storage: file too large")
	ErrNotAllowed = errors.New("storage: file type not allowed")
)
