package hotels

import "time"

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
