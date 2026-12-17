package booking

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type CancelBookingInput struct {
	BookingID string
}

type CancelBookingUseCase struct {
	bookingsRepo bookings.IRepository
	roomsRepo    rooms.IRepository
	usersRepo    users.IRepository
	txRunner     ports.TxRunner
}

func NewCancelBookingUseCase(bookingsRepo bookings.IRepository, roomsRepo rooms.IRepository, usersRepo users.IRepository, txRunner ports.TxRunner) *CancelBookingUseCase {
	return &CancelBookingUseCase{
		bookingsRepo: bookingsRepo,
		roomsRepo:    roomsRepo,
		usersRepo:    usersRepo,
		txRunner:     txRunner,
	}
}

func (uc *CancelBookingUseCase) Execute(ctx context.Context, user users.User, in CancelBookingInput) (bookings.WithItems, error) {
	existingUser, err := uc.usersRepo.FindByCognitoSub(ctx, user.CognitoSub)
	if err != nil {
		return bookings.WithItems{}, err
	}

	return ports.Execute(ctx, uc.txRunner, func(txCtx context.Context) (bookings.WithItems, error) {
		cancelled, alreadyCancelled, err := uc.bookingsRepo.CancelByID(txCtx, in.BookingID, existingUser.ID)
		if err != nil {
			return bookings.WithItems{}, err
		}

		items, err := uc.bookingsRepo.FindItemsByBookingID(txCtx, cancelled.ID)
		if err != nil {
			return bookings.WithItems{}, err
		}
		if !alreadyCancelled {
			for _, item := range items {
				if err := uc.roomsRepo.ReleaseInventory(txCtx, item.RoomID, item.CheckIn, item.CheckOut, item.Quantity); err != nil {
					return bookings.WithItems{}, err
				}
			}
		}

		return bookings.WithItems{
			ID:         cancelled.ID,
			UserID:     cancelled.UserID,
			Status:     cancelled.Status,
			TotalPrice: cancelled.TotalPrice,
			ExpiresAt:  cancelled.ExpiresAt,
			CreatedAt:  cancelled.CreatedAt,
			UpdatedAt:  cancelled.UpdatedAt,
			Items:      items,
		}, nil
	})
}
