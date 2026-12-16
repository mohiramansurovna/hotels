package booking

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
)

type BookingService struct {
	bookingsRepo bookings.IRepository
}

func NewBookingService(bookingsRepo bookings.IRepository) *BookingService {
	return &BookingService{bookingsRepo: bookingsRepo}
}

func (s *BookingService) FindByID(ctx context.Context, id string) (bookings.WithItems, error) {
	booking, err := s.bookingsRepo.FindByID(ctx, id)
	if err != nil {
		return bookings.WithItems{}, err
	}

	items, err := s.bookingsRepo.FindItemsByBookingID(ctx, booking.ID)
	if err != nil {
		return bookings.WithItems{}, err
	}

	return bookings.WithItems{
		ID:         booking.ID,
		UserID:     booking.UserID,
		Status:     booking.Status,
		TotalPrice: booking.TotalPrice,
		ExpiresAt:  booking.ExpiresAt,
		CreatedAt:  booking.CreatedAt,
		UpdatedAt:  booking.UpdatedAt,
		Items:      items,
	}, nil
}
