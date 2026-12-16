package presenters

import (
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
)

type HotelResponse struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	City         string       `json:"city"`
	Address      string       `json:"address"`
	Stars        int16        `json:"stars"`
	Description  string       `json:"description"`
	Amenities    []string     `json:"amenities"`
	Photos       []string     `json:"photos"`
	CheckInTime  string       `json:"check_in_time"`
	CheckOutTime string       `json:"check_out_time"`
	Rooms        []rooms.Room `json:"rooms"`
}

func PresentHotel(h hotels.Hotel, r []rooms.Room) HotelResponse {
	return HotelResponse{
		ID:           h.ID,
		Name:         h.Name,
		City:         h.City,
		Address:      h.Address,
		Stars:        h.Stars,
		Description:  h.Description,
		Amenities:    h.Amenities,
		Photos:       h.Photos,
		CheckInTime:  HourMinutePresenter(h.CheckInTime),
		CheckOutTime: HourMinutePresenter(h.CheckOutTime),
		Rooms:        r,
	}
}
