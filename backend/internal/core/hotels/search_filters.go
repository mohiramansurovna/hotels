package hotels

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type SearchFilters struct {
	City             string
	CheckInTime      *time.Time
	CheckOutTime     *time.Time
	CapacityAdults   int
	CapacityChildren int
	MaxPricePerNight int64

	HotelAmenities []string //7
	RoomAmenities  []string //8
	Page           int      //9
	Limit          int      //10
}

func (f SearchFilters) Validate() error {
	var validationErrors []string

	if f.CheckInTime == nil && f.CheckOutTime != nil {
		validationErrors = append(validationErrors, "check_in: is required when check_out is provided")
	}
	if f.CheckOutTime == nil && f.CheckInTime != nil {
		validationErrors = append(validationErrors, "check_out: is required when check_in is provided")
	}
	if f.CheckInTime != nil && f.CheckOutTime != nil && !f.CheckOutTime.After(*f.CheckInTime) {
		validationErrors = append(validationErrors, "check_out: must be after check_in")
	}
	if f.CheckInTime != nil && f.CheckInTime.IsZero() {
		validationErrors = append(validationErrors, "check_in: must be a valid date")
	}
	if f.CheckOutTime != nil && f.CheckOutTime.IsZero() {
		validationErrors = append(validationErrors, "check_out: must be a valid date")
	}
	if f.CapacityAdults < 0 {
		validationErrors = append(validationErrors, "adults: must be zero or greater")
	}
	if f.CapacityChildren < 0 {
		validationErrors = append(validationErrors, "children: must be zero or greater")
	}
	if f.MaxPricePerNight < 0 {
		validationErrors = append(validationErrors, "max_price: must be zero or greater")
	}
	if f.Page < 1 {
		validationErrors = append(validationErrors, "page: must be at least 1")
	}
	if f.Limit < 1 || f.Limit > 100 {
		validationErrors = append(validationErrors, "limit: must be between 1 and 100")
	}
	for i, amenity := range f.HotelAmenities {
		if amenity == "" {
			validationErrors = append(validationErrors, "hotel_amenities["+strconv.Itoa(i)+"]: must not be empty")
		}
	}
	for i, amenity := range f.RoomAmenities {
		if amenity == "" {
			validationErrors = append(validationErrors, "room_amenities["+strconv.Itoa(i)+"]: must not be empty")
		}
	}

	if len(validationErrors) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrInvalidSearchFilters, strings.Join(validationErrors, "; "))
}
