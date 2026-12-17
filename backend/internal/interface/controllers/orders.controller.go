package controllers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/order"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/orders"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/middleware"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

type OrdersController struct {
	createOrderUseCase *order.CreateOrderUseCase
	ordersService      *order.OrdersService
	auth               func(http.HandlerFunc) http.HandlerFunc
}

func NewOrdersController(createOrderUseCase *order.CreateOrderUseCase, ordersService *order.OrdersService, auth func(http.HandlerFunc) http.HandlerFunc) *OrdersController {
	return &OrdersController{
		createOrderUseCase: createOrderUseCase,
		ordersService:      ordersService,
		auth:               auth,
	}
}

func (c *OrdersController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders/", c.auth(c.createOrder))
	mux.HandleFunc("GET /orders/", c.auth(c.listOrders))
}

func (c *OrdersController) listOrders(w http.ResponseWriter, r *http.Request) {
	result, err := c.ordersService.ListByUser(r.Context(), middleware.Sub(r.Context()))
	if err != nil {
		writeOrdersDomainError(w, err)
		return
	}

	presented := make([]presenters.OrderResponse, 0, len(result))
	for _, o := range result {
		presented = append(presented, presenters.PresentOrder(o))
	}
	httputils.WriteJson(w, http.StatusOK, presented)
}

func (c *OrdersController) createOrder(w http.ResponseWriter, r *http.Request) {
	var req dtos.CreateOrderDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	in, err := req.ToInputOrder()
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	result, err := c.createOrderUseCase.Execute(r.Context(), middleware.Sub(r.Context()), in)
	if err != nil {
		writeOrdersDomainError(w, err)
		return
	}

	httputils.WriteJson(w, http.StatusCreated, presenters.PresentOrder(result))
}

func writeOrdersDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, orders.ErrInvalidAmount):
		httputils.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, orders.ErrInvalidUser):
		httputils.WriteError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, bookings.ErrNotFound), errors.Is(err, orders.ErrNotFound), errors.Is(err, users.ErrUserNotFound):
		httputils.WriteError(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("order request failed", "err", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
