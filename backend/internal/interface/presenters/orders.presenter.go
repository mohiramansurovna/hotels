package presenters

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/orders"
)

type OrderResponse struct {
	ID               string     `json:"id"`
	OrderNumber      int64      `json:"order_number"`
	UserID           string     `json:"user_id"`
	BookingID        string     `json:"booking_id"`
	GuestFirstName   string     `json:"guest_first_name"`
	GuestLastName    string     `json:"guest_last_name"`
	GuestPhoneNumber string     `json:"guest_phone_number"`
	GuestEmail       string     `json:"guest_email"`
	Status           string     `json:"status"`
	Amount           int64      `json:"amount"`
	PaidAt           *time.Time `json:"paid_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func PresentOrder(o orders.Order) OrderResponse {
	var paidAt *time.Time
	if !o.PaidAt.IsZero() {
		paidAt = &o.PaidAt
	}

	return OrderResponse{
		ID:               o.ID,
		OrderNumber:      o.OrderNumber,
		UserID:           o.UserID,
		BookingID:        o.BookingID,
		GuestFirstName:   o.GuestFirstName,
		GuestLastName:    o.GuestLastName,
		GuestPhoneNumber: o.GuestPhoneNumber,
		GuestEmail:       o.GuestEmail,
		Status:           string(o.Status),
		Amount:           o.Amount,
		PaidAt:           paidAt,
		CreatedAt:        o.CreatedAt,
		UpdatedAt:        o.UpdatedAt,
	}
}
