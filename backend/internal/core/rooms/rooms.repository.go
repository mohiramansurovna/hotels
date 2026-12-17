package rooms

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

type IRepository interface {
	FindByID(ctx context.Context, id string) (Room, error)
	IsAvailable(ctx context.Context, roomID string, checkIn, checkOut timec.Date) (bool, error)
	ListByHotelID(ctx context.Context, hotelID string) ([]Room, error)
	ListByIDs(ctx context.Context, IDs []string) ([]Room, error)
	ReserveInventory(ctx context.Context, roomID string, checkIn, checkOut timec.Date, quantity int) error
	ReleaseInventory(ctx context.Context, roomID string, checkIn, checkOut timec.Date, quantity int) error
}
