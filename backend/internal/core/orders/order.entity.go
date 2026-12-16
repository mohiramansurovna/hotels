package orders

import "time"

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
