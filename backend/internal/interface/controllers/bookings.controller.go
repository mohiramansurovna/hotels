package controllers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
	"log/slog"
)

type BookingsController struct {
	createBookingUseCase *booking.CreateBookingUseCase
}

func NewBookingsController(createBookingUseCase *booking.CreateBookingUseCase) *BookingsController {
	return &BookingsController{createBookingUseCase: createBookingUseCase}
}

func (c *BookingsController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /bookings/", c.createBooking)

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
	case errors.Is(err, rooms.ErrNotAvailable):
		httputils.WriteError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("create booking failed", "err", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
