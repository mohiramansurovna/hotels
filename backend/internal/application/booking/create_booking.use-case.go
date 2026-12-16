package booking

import (
	"cmp"
	"context"
	"os"
	"slices"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type CreateBookingInput struct {
	CheckIn  timec.Date
	CheckOut timec.Date
	Items    []CreateBookingItemInput
}

type CreateBookingItemInput struct {
	RoomID   string
	Quantity int
	Adults   int16
	Children int16
}

type CreateBookingUseCase struct {
	roomsRepo    rooms.IRepository
	bookingsRepo bookings.IRepository
	usersRepo    users.IRepository
	txRunner     ports.TxRunner
}

func NewCreateBookingUseCase(roomsRepo rooms.IRepository, bookingsRepo bookings.IRepository, usersRepo users.IRepository, txRunner ports.TxRunner) *CreateBookingUseCase {
	return &CreateBookingUseCase{roomsRepo: roomsRepo, bookingsRepo: bookingsRepo, usersRepo: usersRepo, txRunner: txRunner}
}

func (uc *CreateBookingUseCase) Execute(ctx context.Context, user users.User, in CreateBookingInput) (bookings.WithItems, error) {
	existingUser, err := uc.usersRepo.FindByCognitoSub(ctx, user.CognitoSub)
	if err != nil {
		return bookings.WithItems{}, err
	}

	roomIDs := make([]string, 0, len(in.Items))

	for _, item := range in.Items {
		roomIDs = append(roomIDs, item.RoomID)
	}
	loadedRooms, err := uc.roomsRepo.ListByIDs(ctx, roomIDs)
	if err != nil {
		return bookings.WithItems{}, err
	}

	roomsMap := map[string]rooms.Room{}
	for _, room := range loadedRooms {
		roomsMap[room.ID] = room
	}

	bookingItems := make([]bookings.BookingItem, 0, len(in.Items))

	for _, item := range in.Items {
		room, ok := roomsMap[item.RoomID]
		if !ok {
			return bookings.WithItems{}, rooms.ErrNotFound
		}

		bookingItem, err := bookings.NewBookingItem(bookings.NewBookingItemParams{
			RoomID:           room.ID,
			Quantity:         item.Quantity,
			Adults:           item.Adults,
			Children:         item.Children,
			CheckIn:          in.CheckIn,
			CheckOut:         in.CheckOut,
			PricePerNight:    room.PricePerNight,
			CapacityAdults:   room.CapacityAdults,
			CapacityChildren: room.CapacityChildren,
		})
		if err != nil {
			return bookings.WithItems{}, err
		}
		bookingItems = append(bookingItems, bookingItem)
	}

	slices.SortFunc(bookingItems, func(a, b bookings.BookingItem) int {
		return cmp.Compare(a.RoomID, b.RoomID)
	})

	holdFor, err := time.ParseDuration(os.Getenv("BOOKING_PAYMENT_TIMEOUT"))
	if err != nil {
		holdFor = 15 * time.Minute
	}
	newBooking, err := bookings.NewBooking(existingUser.ID, bookingItems, time.Now(), holdFor)
	if err != nil {
		return bookings.WithItems{}, err
	}

	return ports.Execute(ctx, uc.txRunner, func(txCtx context.Context) (bookings.WithItems, error) {
		saved, err := uc.bookingsRepo.Create(txCtx, newBooking)
		if err != nil {
			return bookings.WithItems{}, err
		}
		savedItems := make([]bookings.BookingItem, 0, len(bookingItems))

		for _, bookingItem := range bookingItems {
			err := uc.roomsRepo.ReserveInventory(txCtx, bookingItem.RoomID, bookingItem.CheckIn, bookingItem.CheckOut, bookingItem.Quantity)
			if err != nil {
				return bookings.WithItems{}, err
			}
			bookingItem.BookingID = saved.ID
			savedItem, err := uc.bookingsRepo.CreateItem(txCtx, bookingItem)
			if err != nil {
				return bookings.WithItems{}, err
			}
			savedItems = append(savedItems, savedItem)
		}
		return bookings.WithItems{
			ID:         saved.ID,
			UserID:     saved.UserID,
			Status:     saved.Status,
			TotalPrice: saved.TotalPrice,
			ExpiresAt:  saved.ExpiresAt,
			CreatedAt:  saved.CreatedAt,
			UpdatedAt:  saved.UpdatedAt,
			Items:      savedItems,
		}, nil
	})

}
