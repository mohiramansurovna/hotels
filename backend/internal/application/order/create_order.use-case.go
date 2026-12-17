package order

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/orders"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type CreateOrderInput struct {
	BookingID        string
	GuestFirstName   string
	GuestLastName    string
	GuestPhoneNumber string
	GuestEmail       string
	Amount           int64
}

type CreateOrderUseCase struct {
	ordersRepo   orders.IRepository
	usersRepo    users.IRepository
	bookingsRepo bookings.IRepository
	txRunner     ports.TxRunner
}

func NewCreateOrderUseCase(ordersRepo orders.IRepository, usersRepo users.IRepository, bookingsRepo bookings.IRepository, txRunner ports.TxRunner) *CreateOrderUseCase {
	return &CreateOrderUseCase{ordersRepo: ordersRepo, usersRepo: usersRepo, bookingsRepo: bookingsRepo, txRunner: txRunner}
}

func (uc *CreateOrderUseCase) Execute(ctx context.Context, cognitoSub string, in CreateOrderInput) (orders.Order, error) {
	/*
		1. get the booking
		these 2 should go to orders.NewOrder(user, booking)
		2. check if booking user is the given user
		3. check amount is the same as booking total
		get new order and give to repo
		get saved order and return
	*/

	return ports.Execute(ctx, uc.txRunner, func(txCtx context.Context) (orders.Order, error) {
		existingUser, err := uc.usersRepo.FindByCognitoSub(txCtx, cognitoSub)
		if err != nil {
			return orders.Order{}, err
		}

		booking, err := uc.bookingsRepo.FindByID(txCtx, in.BookingID)

		if err != nil {
			return orders.Order{}, err
		}

		newOrder, err := orders.NewOrder(orders.NewOrderParams{
			UserID:           existingUser.ID,
			Booking:          booking,
			GuestFirstName:   in.GuestFirstName,
			GuestLastName:    in.GuestLastName,
			GuestPhoneNumber: in.GuestPhoneNumber,
			GuestEmail:       in.GuestEmail,
			Amount:           in.Amount,
		})

		if err != nil {
			return orders.Order{}, err
		}

		return uc.ordersRepo.Create(txCtx, *newOrder)
	})

}
