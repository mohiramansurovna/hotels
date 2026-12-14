package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/catalog"
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

type CatalogController struct {
	catalogService *catalog.CatalogService
}

func NewCatalogController(catalogService *catalog.CatalogService) *CatalogController {
	return &CatalogController{catalogService: catalogService}
}

func (c *CatalogController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /catalog/", c.search)
	mux.HandleFunc("GET /catalog/{id}", c.findById)

}

func (c *CatalogController) findById(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	hotel, hotelRooms, err := c.catalogService.FindById(r.Context(), id)
	if err != nil {
		httputils.WriteJson(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	}
	httputils.WriteJson(w, http.StatusOK, presenters.PresentHotel(hotel, hotelRooms))
}

func (c *CatalogController) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var checkIn, checkOut *time.Time
	if value := q.Get("check_in"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			httputils.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid check_in"})
			return
		}
		checkIn = &parsed
	}

	if value := q.Get("check_out"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			httputils.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid check_out"})
			return
		}
		checkOut = &parsed
	}

	if (checkIn == nil) != (checkOut == nil) {
		httputils.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "check_in and check_out must be provided together"})
		return
	}

	adults, _ := strconv.Atoi(q.Get("adults"))
	children, _ := strconv.Atoi(q.Get("children"))
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	maxPrice, _ := strconv.ParseInt(q.Get("max_price"), 10, 64)

	filters := hotels.SearchFilters{
		City:             q.Get("city"),
		CheckInTime:      checkIn,
		CheckOutTime:     checkOut,
		CapacityAdults:   adults,
		CapacityChildren: children,
		MaxPricePerNight: maxPrice,
		HotelAmenities:   q["hotel_amenities"],
		RoomAmenities:    q["room_amenities"],
		Page:             page,
		Limit:            limit,
	}

	result, err := c.catalogService.Search(r.Context(), filters)
	if err != nil {
		httputils.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	httputils.WriteJson(w, http.StatusOK, presenters.PresentSearchHotelResultWithPagination(result))
}
