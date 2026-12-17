package booking

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type BookingService struct {
	bookingsRepo bookings.IRepository
	usersRepo    users.IRepository
}

func NewBookingService(bookingsRepo bookings.IRepository, usersRepo users.IRepository) *BookingService {
	return &BookingService{bookingsRepo: bookingsRepo, usersRepo: usersRepo}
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

func (s *BookingService) ListByUser(ctx context.Context, cognitoSub string) ([]bookings.WithItems, error) {
	user, err := s.usersRepo.FindByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return nil, err
	}

	userBookings, err := s.bookingsRepo.ListByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	result := make([]bookings.WithItems, 0, len(userBookings))
	for _, booking := range userBookings {
		items, err := s.bookingsRepo.FindItemsByBookingID(ctx, booking.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, bookings.WithItems{
			ID:         booking.ID,
			UserID:     booking.UserID,
			Status:     booking.Status,
			TotalPrice: booking.TotalPrice,
			ExpiresAt:  booking.ExpiresAt,
			CreatedAt:  booking.CreatedAt,
			UpdatedAt:  booking.UpdatedAt,
			Items:      items,
		})
	}
	return result, nil
}
