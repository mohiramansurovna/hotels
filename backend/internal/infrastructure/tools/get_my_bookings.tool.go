package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

const getMyBookingsSchema = `{
  "type": "object",
  "properties": {}
}`

type GetMyBookingsTool struct {
	bookingService *booking.BookingService
}

var _ Tool = (*GetMyBookingsTool)(nil)

func NewGetMyBookingsTool(bookingService *booking.BookingService) *GetMyBookingsTool {
	return &GetMyBookingsTool{bookingService: bookingService}
}

func (t *GetMyBookingsTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "get_my_bookings",
		Description: "List all bookings belonging to the signed-in user, including their status, totals, dates, and room items.",
		Parameters:  json.RawMessage(getMyBookingsSchema),
	}
}

func (t *GetMyBookingsTool) Execute(ctx context.Context, user users.User, raw json.RawMessage) (Result, error) {
	var args struct{}
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	bookings, err := t.bookingService.ListByUser(ctx, user.CognitoSub)
	if err != nil {
		return Result{}, err
	}

	response := make([]presenters.BookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		response = append(response, presenters.BookingsWithItemsPresenter(booking))
	}
	uiData, err := json.Marshal(response)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Content: map[string]any{"bookings": response},
		UI:      &chats.UI{Type: chats.UIBookingList, Data: uiData},
	}, nil
}
