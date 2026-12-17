package controllers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/catalog"
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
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
	mux.HandleFunc("GET /catalog/room/{id}", c.findRoomByID)
	mux.HandleFunc("GET /catalog/room/{id}/available", c.checkRoomAvailability)
}

func (c *CatalogController) checkRoomAvailability(w http.ResponseWriter, r *http.Request) {
	query := dtos.CheckRoomAvailabilityQueryFromValues(r.URL.Query())
	checkIn, checkOut, err := query.ToDates()
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	available, err := c.catalogService.IsRoomAvailable(r.Context(), r.PathValue("id"), checkIn, checkOut)
	if errors.Is(err, rooms.ErrNotFound) {
		httputils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("catalog room availability check failed", "err", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httputils.WriteJson(w, http.StatusOK, available)
}

func (c *CatalogController) findRoomByID(w http.ResponseWriter, r *http.Request) {
	room, err := c.catalogService.FindRoomByID(r.Context(), r.PathValue("id"))
	if errors.Is(err, rooms.ErrNotFound) {
		httputils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("catalog room lookup failed", "err", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httputils.WriteJson(w, http.StatusOK, presenters.PresentRoom(room))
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
	query, err := dtos.SearchHotelsQueryFromValues(r.URL.Query())
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}
	filters, err := query.ToFilters()
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	result, err := c.catalogService.Search(r.Context(), filters)
	if err != nil {
		if errors.Is(err, hotels.ErrInvalidSearchFilters) {
			httputils.WriteValidationError(w, err)
			return
		}
		httputils.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	httputils.WriteJson(w, http.StatusOK, presenters.PresentSearchHotelResultWithPagination(result))
}
