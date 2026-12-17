package dtos

import (
	"github.com/mohiramansurovna/hotels/backend/internal/application/order"
)

type CreateOrderDTO struct {
	BookingID        string `json:"booking_id" validate:"required,uuid"`
	GuestFirstName   string `json:"guest_first_name" validate:"required"`
	GuestLastName    string `json:"guest_last_name" validate:"required"`
	GuestPhoneNumber string `json:"guest_phone_number" validate:"required"`
	GuestEmail       string `json:"guest_email" validate:"required,email"`
	Amount           int64  `json:"amount" validate:"required,gt=0"`
}

func (dto CreateOrderDTO) ValidateOrder() error {
	return validateStruct(dto)
}

func (dto CreateOrderDTO) ToInputOrder() (order.CreateOrderInput, error) {
	if err := dto.ValidateOrder(); err != nil {
		return order.CreateOrderInput{}, err
	}

	return order.CreateOrderInput{
		BookingID:        dto.BookingID,
		GuestFirstName:   dto.GuestFirstName,
		GuestLastName:    dto.GuestLastName,
		GuestPhoneNumber: dto.GuestPhoneNumber,
		GuestEmail:       dto.GuestEmail,
		Amount:           dto.Amount,
	}, nil
}
