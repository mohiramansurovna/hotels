package bookings

import "errors"

var (
	ErrNotFound         = errors.New("booking not found")
	ErrNotCancellable   = errors.New("booking cannot be cancelled in its current status")
	ErrInvalidDates     = errors.New("check-out must be after check-in")
	ErrInvalidQuantity  = errors.New("quantity must be at least 1")
	ErrInvalidGuests    = errors.New("at least one adult is required")
	ErrCapacityExceeded = errors.New("guests exceed room capacity")
	ErrEmptyBooking     = errors.New("booking must have at least one item")
)
