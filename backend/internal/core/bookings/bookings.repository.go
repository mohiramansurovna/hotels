package bookings

import "context"

type IRepository interface {
	//create findById listByUserId Update
	Create(ctx context.Context, b Booking) (Booking, error)
	CreateItem(ctx context.Context, i BookingItem) (BookingItem, error)
	FindByID(ctx context.Context, ID string) (Booking, error)
	FindItemsByBookingID(ctx context.Context, bookingID string) ([]BookingItem, error)
	// ListByUserID(ctx context.Context, userID string) ([]Booking, error)
	// Update(ctx context.Context /*update args not whole booking entity*/) (Booking, error) //only for status update
}
