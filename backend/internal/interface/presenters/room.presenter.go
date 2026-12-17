package presenters

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
)

type RoomResponse struct {
	ID               string    `json:"id"`
	HotelID          string    `json:"hotel_id"`
	Name             string    `json:"name"`
	CapacityAdults   int       `json:"capacity_adults"`
	CapacityChildren int       `json:"capacity_children"`
	AreaSqm          int       `json:"area_sqm"`
	Beds             string    `json:"beds"`
	Amenities        []string  `json:"amenities"`
	Photos           []string  `json:"photos"`
	PricePerNight    int64     `json:"price_per_night"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func PresentRoom(room rooms.Room) RoomResponse {
	return RoomResponse{
		ID:               room.ID,
		HotelID:          room.HotelID,
		Name:             room.Name,
		CapacityAdults:   room.CapacityAdults,
		CapacityChildren: room.CapacityChildren,
		AreaSqm:          room.AreaSqm,
		Beds:             room.Beds,
		Amenities:        room.Amenities,
		Photos:           room.Photos,
		PricePerNight:    room.PricePerNight,
		CreatedAt:        room.CreatedAt,
		UpdatedAt:        room.UpdatedAt,
	}
}
