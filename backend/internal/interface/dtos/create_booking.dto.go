package dtos

import (
	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
)

type CreateBookingDTO struct {
	CheckIn  string                 `json:"check_in" validate:"required,datetime=02-01-2006"`
	CheckOut string                 `json:"check_out" validate:"required,datetime=02-01-2006"`
	Items    []CreateBookingItemDTO `json:"items" validate:"required,min=1,dive"`
}

type CreateBookingItemDTO struct {
	RoomTypeID string `json:"room_id" validate:"required,uuid"`
	Quantity   int    `json:"quantity" validate:"required,gte=1,lte=1000"`
	Adults     int    `json:"adults" validate:"required,gte=1,lte=32767"`
	Children   int    `json:"children" validate:"gte=0,lte=32767"`
}

func (dto CreateBookingDTO) ValidateBooking() error {
	return validateStruct(dto)
}

func (dto CreateBookingDTO) ToInputBooking() (booking.CreateBookingInput, error) {
	if err := dto.ValidateBooking(); err != nil {
		return booking.CreateBookingInput{}, err
	}

	checkIn, err := DateDTO(dto.CheckIn)
	if err != nil {
		return booking.CreateBookingInput{}, err
	}
	checkOut, err := DateDTO(dto.CheckOut)
	if err != nil {
		return booking.CreateBookingInput{}, err
	}

	input := booking.CreateBookingInput{
		CheckIn:  checkIn,
		CheckOut: checkOut,
		Items:    make([]booking.CreateBookingItemInput, 0, len(dto.Items)),
	}
	for _, item := range dto.Items {
		input.Items = append(input.Items, booking.CreateBookingItemInput{
			RoomID:   item.RoomTypeID,
			Quantity: item.Quantity,
			Adults:   int16(item.Adults),
			Children: int16(item.Children),
		})
	}

	return input, nil
}
