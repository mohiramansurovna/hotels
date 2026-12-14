package hotels

import "github.com/mohiramansurovna/hotels/backend/internal/core/timec"

type SearchRoomResult struct {
	ID               string
	Name             string
	CapacityAdults   int
	CapacityChildren int
	AreaSqm          int
	Beds             string
	Amenities        []string
	Photos           []string
	PricePerNight    int64
	TotalPrice       int64
}

type SearchHotelResult struct {
	ID           string
	Name         string
	City         string
	Address      string
	Stars        int16
	Description  string
	Amenities    []string
	Photos       []string
	CheckInTime  timec.HourMinute
	CheckOutTime timec.HourMinute
	Rooms        []SearchRoomResult
}
type SearchResultWithPagination struct {
	Items        []SearchHotelResult
	Page         int
	TotalPages   int
	TotalResults int64
}
