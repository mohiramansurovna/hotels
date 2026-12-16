package presenters

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
)

type BookingResponse struct {
	ID         string                `json:"id"`
	UserID     string                `json:"user_id"`
	Status     string                `json:"status"`
	TotalPrice int64                 `json:"total_price"`
	ExpiresAt  time.Time             `json:"expires_at"`
	CreatedAt  time.Time             `json:"created_at"`
	Items      []BookingItemResponse `json:"items"`
}

type BookingItemResponse struct {
	ID            string `json:"id"`
	RoomID        string `json:"room_id"`
	Quantity      int    `json:"quantity"`
	Adults        int16  `json:"adults"`
	Children      int16  `json:"children"`
	PricePerNight int64  `json:"price_per_night"`
	TotalPrice    int64  `json:"total_price"`
	CheckIn       string `json:"check_in"`
	CheckOut      string `json:"check_out"`
}

func BookingsWithItemsPresenter(b bookings.WithItems) BookingResponse {
	items := make([]BookingItemResponse, 0, len(b.Items))
	for _, it := range b.Items {
		items = append(items, BookingItemResponse{
			ID:            it.ID,
			RoomID:        it.RoomID,
			Quantity:      it.Quantity,
			Adults:        it.Adults,
			Children:      it.Children,
			PricePerNight: it.PricePerNight,
			TotalPrice:    it.TotalPrice,
			CheckIn:       DatePresenter(it.CheckIn),
			CheckOut:      DatePresenter(it.CheckOut),
		})
	}

	return BookingResponse{
		ID:         b.ID,
		UserID:     b.UserID,
		Status:     string(b.Status),
		TotalPrice: b.TotalPrice,
		ExpiresAt:  b.ExpiresAt,
		CreatedAt:  b.CreatedAt,
		Items:      items,
	}
}
