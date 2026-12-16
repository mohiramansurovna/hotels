package controllers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

type BookingsController struct {
	createBookingUseCase *booking.CreateBookingUseCase
	bookingService       *booking.BookingService
}

func NewBookingsController(createBookingUseCase *booking.CreateBookingUseCase, bookingService *booking.BookingService) *BookingsController {
	return &BookingsController{
		createBookingUseCase: createBookingUseCase,
		bookingService:       bookingService,
	}
}

func (c *BookingsController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /bookings/", c.createBooking)
	mux.HandleFunc("GET /bookings/{id}", c.findByID)
}

func (c *BookingsController) findByID(w http.ResponseWriter, r *http.Request) {
	result, err := c.bookingService.FindByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputils.WriteJson(w, http.StatusOK, presenters.BookingsWithItemsPresenter(result))
}

func (c *BookingsController) createBooking(w http.ResponseWriter, r *http.Request) {
	var req dtos.CreateBookingDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	in, err := req.ToInput()
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	result, err := c.createBookingUseCase.Execute(r.Context(), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputils.WriteJson(w, http.StatusCreated, presenters.BookingsWithItemsPresenter(result))
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, bookings.ErrInvalidDates),
		errors.Is(err, bookings.ErrInvalidQuantity),
		errors.Is(err, bookings.ErrInvalidGuests),
		errors.Is(err, bookings.ErrCapacityExceeded),
		errors.Is(err, bookings.ErrEmptyBooking):
		httputils.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, rooms.ErrNotFound):
		httputils.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, bookings.ErrNotFound):
		httputils.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, rooms.ErrNotAvailable):
		httputils.WriteError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("booking request failed", "err", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
