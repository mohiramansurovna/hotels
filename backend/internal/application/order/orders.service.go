package order

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/orders"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type OrdersService struct {
	ordersRepo orders.IRepository
	usersRepo  users.IRepository
}

func NewOrdersService(ordersRepo orders.IRepository, usersRepo users.IRepository) *OrdersService {
	return &OrdersService{ordersRepo: ordersRepo, usersRepo: usersRepo}
}

func (s *OrdersService) ListByUser(ctx context.Context, cognitoSub string) ([]orders.Order, error) {
	user, err := s.usersRepo.FindByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return nil, err
	}

	return s.ordersRepo.ListByUserId(ctx, user.ID)
}
