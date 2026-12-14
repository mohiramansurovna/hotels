package rooms

import "time"

type Room struct {
	ID               string
	HotelID          string
	Name             string
	CapacityAdults   int
	CapacityChildren int
	AreaSqm          int
	Beds             string
	Amenities        []string
	Photos           []string
	PricePerNight    int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
