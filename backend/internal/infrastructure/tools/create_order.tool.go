package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mohiramansurovna/hotels/backend/internal/application/order"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

const createOrderSchema = `{
  "type": "object",
  "properties": {
    "booking_id": {"type": "string", "description": "ID of the booking to order"},
    "guest_first_name": {"type": "string", "description": "First name of the guest"},
    "guest_last_name": {"type": "string", "description": "Last name of the guest"},
    "guest_phone_number": {"type": "string", "description": "Guest phone number"},
    "guest_email": {"type": "string", "description": "Guest email address"},
    "amount": {"type": "integer", "description": "Booking total amount in UZS"}
  },
  "required": ["booking_id", "guest_first_name", "guest_last_name", "guest_phone_number", "guest_email", "amount"]
}`

type createOrderArgs struct {
	BookingID        string `json:"booking_id"`
	GuestFirstName   string `json:"guest_first_name"`
	GuestLastName    string `json:"guest_last_name"`
	GuestPhoneNumber string `json:"guest_phone_number"`
	GuestEmail       string `json:"guest_email"`
	Amount           int64  `json:"amount"`
}

type CreateOrderTool struct {
	createOrder *order.CreateOrderUseCase
}

var _ Tool = (*CreateOrderTool)(nil)

func NewCreateOrderTool(createOrder *order.CreateOrderUseCase) *CreateOrderTool {
	return &CreateOrderTool{createOrder: createOrder}
}

func (t *CreateOrderTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "create_order",
		Description: "Create a payment order for a booking. Only call after the user explicitly confirms the booking and payment details; amount must equal the booking total in UZS.",
		Parameters:  json.RawMessage(createOrderSchema),
	}
}

func (t *CreateOrderTool) Execute(ctx context.Context, user users.User, raw json.RawMessage) (Result, error) {
	var args createOrderArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	input, err := (dtos.CreateOrderDTO{
		BookingID:        args.BookingID,
		GuestFirstName:   args.GuestFirstName,
		GuestLastName:    args.GuestLastName,
		GuestPhoneNumber: args.GuestPhoneNumber,
		GuestEmail:       args.GuestEmail,
		Amount:           args.Amount,
	}).ToInputOrder()
	if err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	created, err := t.createOrder.Execute(ctx, user.CognitoSub, input)
	if err != nil {
		return Result{}, err
	}

	response := presenters.PresentOrder(created)
	uiData, err := json.Marshal(response)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Content: map[string]any{"order": response},
		UI:      &chats.UI{Type: chats.UIOrder, Data: uiData},
	}, nil
}
