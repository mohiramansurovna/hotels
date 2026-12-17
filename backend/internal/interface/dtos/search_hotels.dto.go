package dtos

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
)

type SearchHotelsQueryDTO struct {
	City             string   `query:"city"`
	CheckIn          string   `query:"check_in" validate:"omitempty,datetime=02-01-2006"`
	CheckOut         string   `query:"check_out" validate:"omitempty,datetime=02-01-2006"`
	Adults           int      `query:"adults" validate:"gte=0"`
	Children         int      `query:"children" validate:"gte=0"`
	MaxPricePerNight int64    `query:"max_price" validate:"gte=0"`
	HotelAmenities   []string `query:"hotel_amenities" validate:"dive,required"`
	RoomAmenities    []string `query:"room_amenities" validate:"dive,required"`
	Page             int      `query:"page" validate:"gte=1"`
	Limit            int      `query:"limit" validate:"gte=1,lte=100"`
}

func SearchHotelsQueryFromValues(values url.Values) (SearchHotelsQueryDTO, error) {
	dto := SearchHotelsQueryDTO{
		City:           values.Get("city"),
		HotelAmenities: values["hotel_amenities"],
		RoomAmenities:  values["room_amenities"],
		Page:           1,
		Limit:          20,
		CheckIn:        values.Get("check_in"),
		CheckOut:       values.Get("check_out"),
	}

	var validationErrors []error
	var err error
	if dto.Adults, err = parseInt(values, "adults", 0); err != nil {
		validationErrors = append(validationErrors, errors.New("adults: must be an integer"))
	}
	if dto.Children, err = parseInt(values, "children", 0); err != nil {
		validationErrors = append(validationErrors, errors.New("children: must be an integer"))
	}
	if dto.MaxPricePerNight, err = parseInt64(values, "max_price", 0); err != nil {
		validationErrors = append(validationErrors, errors.New("max_price: must be an integer"))
	}
	if dto.Page, err = parseInt(values, "page", 1); err != nil {
		validationErrors = append(validationErrors, errors.New("page: must be an integer"))
	}
	if dto.Limit, err = parseInt(values, "limit", 20); err != nil {
		validationErrors = append(validationErrors, errors.New("limit: must be an integer"))
	}
	if len(validationErrors) > 0 {
		return SearchHotelsQueryDTO{}, errors.Join(validationErrors...)
	}

	return dto, nil
}

func (dto SearchHotelsQueryDTO) ValidateHotel() error {
	if err := validateStruct(dto); err != nil {
		return err
	}

	var validationErrors []string
	if dto.CheckIn == "" && dto.CheckOut != "" {
		validationErrors = append(validationErrors, "check_in: is required when check_out is provided")
	}
	if dto.CheckOut == "" && dto.CheckIn != "" {
		validationErrors = append(validationErrors, "check_out: is required when check_in is provided")
	}
	if len(validationErrors) == 0 {
		return nil
	}
	return errors.New(strings.Join(validationErrors, "; "))
}

func (dto SearchHotelsQueryDTO) ToFilters() (hotels.SearchFilters, error) {
	if err := dto.ValidateHotel(); err != nil {
		return hotels.SearchFilters{}, err
	}

	filters := hotels.SearchFilters{
		City:             dto.City,
		CapacityAdults:   dto.Adults,
		CapacityChildren: dto.Children,
		MaxPricePerNight: dto.MaxPricePerNight,
		HotelAmenities:   dto.HotelAmenities,
		RoomAmenities:    dto.RoomAmenities,
		Page:             dto.Page,
		Limit:            dto.Limit,
	}
	if dto.CheckIn != "" {
		checkIn, err := time.Parse("02-01-2006", dto.CheckIn)
		if err != nil {
			return hotels.SearchFilters{}, err
		}
		filters.CheckInTime = &checkIn
	}
	if dto.CheckOut != "" {
		checkOut, err := time.Parse("02-01-2006", dto.CheckOut)
		if err != nil {
			return hotels.SearchFilters{}, err
		}
		filters.CheckOutTime = &checkOut
	}
	return filters, nil
}

func parseInt(values url.Values, key string, defaultValue int) (int, error) {
	rawValues, exists := values[key]
	if !exists {
		return defaultValue, nil
	}
	if len(rawValues) == 0 {
		return 0, strconv.ErrSyntax
	}
	return strconv.Atoi(rawValues[0])
}

func parseInt64(values url.Values, key string, defaultValue int64) (int64, error) {
	rawValues, exists := values[key]
	if !exists {
		return defaultValue, nil
	}
	if len(rawValues) == 0 {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseInt(rawValues[0], 10, 64)
}
