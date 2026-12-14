package rooms

import (
	"context"
)

type IRepository interface {
	ListByHotelId(ctx context.Context, hotelID string) ([]Room, error)
}
