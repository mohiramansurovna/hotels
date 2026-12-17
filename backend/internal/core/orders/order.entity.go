package orders

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
)

type Status string

const (
	StatusCreated  Status = "created"
	StatusPaid     Status = "paid"
	StatusFailed   Status = "failed"
	StatusRefunded Status = "refunded"
)

type Order struct {
	ID               string
	OrderNumber      int64
	UserID           string
	BookingID        string
	GuestFirstName   string
	GuestLastName    string
	GuestPhoneNumber string
	GuestEmail       string
	Status           Status
	Amount           int64
	PaidAt           time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type NewOrderParams struct {
	UserID           string
	Booking          bookings.Booking
	GuestFirstName   string
	GuestLastName    string
	GuestPhoneNumber string
	GuestEmail       string
	Amount           int64
}

func NewOrder(o NewOrderParams) (*Order, error) {

	if o.UserID != o.Booking.UserID {
		return &Order{}, ErrInvalidUser
	}

	if o.Amount != o.Booking.TotalPrice {
		return &Order{}, ErrInvalidAmount
	}

	return &Order{
		UserID:           o.UserID,
		BookingID:        o.Booking.ID,
		GuestFirstName:   o.GuestFirstName,
		GuestLastName:    o.GuestLastName,
		GuestPhoneNumber: o.GuestPhoneNumber,
		GuestEmail:       o.GuestEmail,
		Status:           StatusCreated,
		Amount:           o.Amount,
	}, nil
}
