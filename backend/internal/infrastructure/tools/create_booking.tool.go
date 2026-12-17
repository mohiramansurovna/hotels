package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

const createBookingSchema = `{
  "type": "object",
  "properties": {
    "check_in": {"type": "string", "description": "Check-in date, YYYY-MM-DD"},
    "check_out": {"type": "string", "description": "Check-out date, YYYY-MM-DD, after check_in"},
    "items": {
      "type": "array",
      "description": "Room types and guest counts to reserve",
      "items": {
        "type": "object",
        "properties": {
          "room_id": {"type": "string", "description": "Room type ID"},
          "quantity": {"type": "integer", "description": "Number of rooms to reserve"},
          "adults": {"type": "integer", "description": "Number of adults"},
          "children": {"type": "integer", "description": "Number of children, 0 if none"}
        },
        "required": ["room_id", "quantity", "adults", "children"]
      }
    }
  },
  "required": ["check_in", "check_out", "items"]
}`

type createBookingArgs struct {
	CheckIn  string                      `json:"check_in"`
	CheckOut string                      `json:"check_out"`
	Items    []dtos.CreateBookingItemDTO `json:"items"`
}

type CreateBookingTool struct {
	createBooking *booking.CreateBookingUseCase
}

var _ Tool = (*CreateBookingTool)(nil)

func NewCreateBookingTool(createBooking *booking.CreateBookingUseCase) *CreateBookingTool {
	return &CreateBookingTool{createBooking: createBooking}
}

func (t *CreateBookingTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "create_booking",
		Description: "Create a pending room booking that temporarily holds inventory for payment. Only call after the user explicitly confirms the booking details.",
		Parameters:  json.RawMessage(createBookingSchema),
	}
}

func (t *CreateBookingTool) Execute(ctx context.Context, user users.User, raw json.RawMessage) (Result, error) {
	var args createBookingArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	checkIn, err := time.Parse(isoDateLayout, args.CheckIn)
	if err != nil {
		return Result{}, fmt.Errorf("%w: check_in must be YYYY-MM-DD", chats.ErrInvalidArgs)
	}
	checkOut, err := time.Parse(isoDateLayout, args.CheckOut)
	if err != nil {
		return Result{}, fmt.Errorf("%w: check_out must be YYYY-MM-DD", chats.ErrInvalidArgs)
	}

	input, err := (dtos.CreateBookingDTO{
		CheckIn:  checkIn.Format(httpDateLayout),
		CheckOut: checkOut.Format(httpDateLayout),
		Items:    args.Items,
	}).ToInputBooking()
	if err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	created, err := t.createBooking.Execute(ctx, user, input)
	if err != nil {
		return Result{}, err
	}

	response := presenters.BookingsWithItemsPresenter(created)
	uiData, err := json.Marshal(response)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Content: map[string]any{"booking": response},
		UI:      &chats.UI{Type: chats.UIBooking, Data: uiData},
	}, nil
}
