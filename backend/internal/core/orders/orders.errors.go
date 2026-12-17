package orders

import "errors"

var (
	ErrNotFound      = errors.New("order not found")
	ErrInvalidAmount = errors.New("order amount doesn't match booking's")
	ErrInvalidUser   = errors.New("booking and order should be created from the same user")
)
