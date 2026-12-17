package orders

import "context"

type IRepository interface {
	Create(ctx context.Context, o Order) (Order, error)
	ListByUserId(ctx context.Context, userID string) ([]Order, error)
	// UpdateStatus(ctx context.Context, o Order) error
}
