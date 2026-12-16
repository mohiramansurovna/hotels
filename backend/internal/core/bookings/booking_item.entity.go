package bookings

import "github.com/mohiramansurovna/hotels/backend/internal/core/timec"

type BookingItem struct {
	ID            string
	BookingID     string
	RoomID        string
	Quantity      int
	Adults        int16
	Children      int16
	PricePerNight int64
	TotalPrice    int64
	CheckIn       timec.Date
	CheckOut      timec.Date
}

type NewBookingItemParams struct {
	RoomID           string
	Quantity         int
	Adults           int16
	Children         int16
	CheckIn          timec.Date
	CheckOut         timec.Date
	PricePerNight    int64
	CapacityAdults   int
	CapacityChildren int
}

func NewBookingItem(p NewBookingItemParams) (BookingItem, error) {
	nights := p.CheckIn.Nights(p.CheckOut)
	if nights < 1 {
		return BookingItem{}, ErrInvalidDates
	}
	if p.Quantity < 1 {
		return BookingItem{}, ErrInvalidQuantity
	}
	if p.Adults < 1 || p.Children < 0 {
		return BookingItem{}, ErrInvalidGuests
	}
	if int(p.Adults) > p.CapacityAdults*p.Quantity ||
		int(p.Children) > p.CapacityChildren*p.Quantity {
		return BookingItem{}, ErrCapacityExceeded
	}

	return BookingItem{
		RoomID:        p.RoomID,
		Quantity:      p.Quantity,
		Adults:        p.Adults,
		Children:      p.Children,
		PricePerNight: p.PricePerNight,
		TotalPrice:    p.PricePerNight * int64(nights) * int64(p.Quantity),
		CheckIn:       p.CheckIn,
		CheckOut:      p.CheckOut,
	}, nil
}
