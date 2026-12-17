package dtos

import (
	"errors"
	"net/url"

	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

type CheckRoomAvailabilityQueryDTO struct {
	CheckIn  string `query:"checkIn" validate:"required,datetime=02-01-2006"`
	CheckOut string `query:"checkOut" validate:"required,datetime=02-01-2006"`
}

func CheckRoomAvailabilityQueryFromValues(values url.Values) CheckRoomAvailabilityQueryDTO {
	return CheckRoomAvailabilityQueryDTO{
		CheckIn:  values.Get("checkIn"),
		CheckOut: values.Get("checkOut"),
	}
}

func (dto CheckRoomAvailabilityQueryDTO) ToDates() (timec.Date, timec.Date, error) {
	if err := validateStruct(dto); err != nil {
		return timec.Date{}, timec.Date{}, err
	}

	checkIn, err := DateDTO(dto.CheckIn)
	if err != nil {
		return timec.Date{}, timec.Date{}, err
	}
	checkOut, err := DateDTO(dto.CheckOut)
	if err != nil {
		return timec.Date{}, timec.Date{}, err
	}
	if !checkOut.Value.After(checkIn.Value) {
		return timec.Date{}, timec.Date{}, errors.New("checkOut must be after checkIn")
	}

	return checkIn, checkOut, nil
}
