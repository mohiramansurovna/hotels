package presenters

import "github.com/mohiramansurovna/hotels/backend/internal/core/hotels"

type SearchRoomResultResponse struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	CapacityAdults   int      `json:"capacity_adults"`
	CapacityChildren int      `json:"capacity_children"`
	AreaSqm          int      `json:"area_sqm"`
	Beds             string   `json:"beds"`
	Amenities        []string `json:"amenities"`
	Photos           []string `json:"photos"`
	PricePerNight    int64    `json:"price_per_night"`
	TotalPrice       int64    `json:"total_price"`
}

type SearchHotelResultResponse struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	City         string                     `json:"city"`
	Address      string                     `json:"address"`
	Stars        int16                      `json:"stars"`
	Description  string                     `json:"description"`
	Amenities    []string                   `json:"amenities"`
	Photos       []string                   `json:"photos"`
	CheckInTime  string                     `json:"check_in_time"`
	CheckOutTime string                     `json:"check_out_time"`
	Rooms        []SearchRoomResultResponse `json:"rooms"`
}

type SearchResultWithPaginationResponse struct {
	Items        []SearchHotelResultResponse `json:"items"`
	Page         int                         `json:"page"`
	TotalPages   int                         `json:"total_pages"`
	TotalResults int64                       `json:"total_results"`
}

func presentSearchRoomResult(rooms []hotels.SearchRoomResult) []SearchRoomResultResponse {

	result := make([]SearchRoomResultResponse, 0, len(rooms))

	for _, r := range rooms {
		result = append(result, SearchRoomResultResponse{

			ID:               r.ID,
			Name:             r.Name,
			CapacityAdults:   r.CapacityAdults,
			CapacityChildren: r.CapacityChildren,
			AreaSqm:          r.AreaSqm,
			Beds:             r.Beds,
			Amenities:        r.Amenities,
			Photos:           r.Photos,
			PricePerNight:    r.PricePerNight,
			TotalPrice:       r.TotalPrice,
		})
	}
	return result
}

func presentSearchHotelResult(hotels []hotels.SearchHotelResult) []SearchHotelResultResponse {
	result := make([]SearchHotelResultResponse, 0, len(hotels))

	for _, h := range hotels {
		result = append(result, SearchHotelResultResponse{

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
			Rooms:        presentSearchRoomResult(h.Rooms),
		})
	}
	return result
}
func PresentSearchHotelResultWithPagination(d hotels.SearchResultWithPagination) SearchResultWithPaginationResponse {
	return SearchResultWithPaginationResponse{
		Items:        presentSearchHotelResult(d.Items),
		Page:         d.Page,
		TotalPages:   d.TotalPages,
		TotalResults: d.TotalResults,
	}
}
