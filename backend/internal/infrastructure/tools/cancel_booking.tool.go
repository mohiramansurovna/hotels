package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

const cancelBookingSchema = `{
  "type": "object",
  "properties": {
    "booking_id": {"type": "string", "description": "ID of the booking to cancel"}
  },
  "required": ["booking_id"]
}`

const cancellationMessage = "Your booking is cancelled. If payment has been made, your refund will be issued shortly."

type cancelBookingArgs struct {
	BookingID string `json:"booking_id"`
}

type CancelBookingTool struct {
	cancelBooking *booking.CancelBookingUseCase
}

var _ Tool = (*CancelBookingTool)(nil)

func NewCancelBookingTool(cancelBooking *booking.CancelBookingUseCase) *CancelBookingTool {
	return &CancelBookingTool{cancelBooking: cancelBooking}
}

func (t *CancelBookingTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "cancel_booking",
		Description: "Cancel one of the signed-in user's pending or confirmed bookings. Only call after the user explicitly asks to cancel. If payment has been made, tell the user their refund will be issued shortly.",
		Parameters:  json.RawMessage(cancelBookingSchema),
	}
}

func (t *CancelBookingTool) Execute(ctx context.Context, user users.User, raw json.RawMessage) (Result, error) {
	var args cancelBookingArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}
	args.BookingID = strings.TrimSpace(args.BookingID)
	var bookingID pgtype.UUID
	if err := bookingID.Scan(args.BookingID); err != nil {
		return Result{}, fmt.Errorf("%w: booking_id must be a UUID", chats.ErrInvalidArgs)
	}

	cancelled, err := t.cancelBooking.Execute(ctx, user, booking.CancelBookingInput{BookingID: args.BookingID})
	if err != nil {
		return Result{}, err
	}

	response := presenters.BookingsWithItemsPresenter(cancelled)
	uiData, err := json.Marshal(response)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Content: map[string]any{
			"booking": response,
			"message": cancellationMessage,
		},
		UI: &chats.UI{Type: chats.UIBooking, Data: uiData},
	}, nil
}
