package bookings

import "time"

type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusCompleted Status = "completed"
	StatusCancelled Status = "cancelled"
	StatusExpired   Status = "expired"
)

type Booking struct {
	ID         string
	UserID     string
	Status     Status
	TotalPrice int64
	ExpiresAt  time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type WithItems struct {
	ID         string
	UserID     string
	Status     Status
	TotalPrice int64
	ExpiresAt  time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Items      []BookingItem
}

func NewBooking(userID string, items []BookingItem, now time.Time, holdFor time.Duration) (Booking, error) {
	if len(items) == 0 {
		return Booking{}, ErrEmptyBooking
	}

	var total int64
	for _, it := range items {
		total += it.TotalPrice
	}

	return Booking{
		UserID:     userID,
		Status:     StatusPending,
		TotalPrice: total,
		ExpiresAt:  now.Add(holdFor),
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}
