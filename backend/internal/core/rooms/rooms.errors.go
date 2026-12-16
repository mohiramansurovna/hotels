package rooms

import "errors"

var (
	ErrNotFound     = errors.New("room not found")
	ErrNotAvailable = errors.New("room not available")
)
