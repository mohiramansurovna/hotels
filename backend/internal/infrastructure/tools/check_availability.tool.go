package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/catalog"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

const checkAvailabilitySchema = `{
  "type": "object",
  "properties": {
    "room_id": {"type": "string", "description": "ID of the room type to check"},
    "check_in": {"type": "string", "description": "Check-in date, YYYY-MM-DD"},
    "check_out": {"type": "string", "description": "Check-out date, YYYY-MM-DD, after check_in"}
  },
  "required": ["room_id", "check_in", "check_out"]
}`

type checkAvailabilityArgs struct {
	RoomID   string `json:"room_id"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
}

type availabilityResult struct {
	RoomID    string `json:"room_id"`
	CheckIn   string `json:"check_in"`
	CheckOut  string `json:"check_out"`
	Available bool   `json:"available"`
}

type CheckAvailabilityTool struct {
	catalogService *catalog.CatalogService
}

var _ Tool = (*CheckAvailabilityTool)(nil)

func NewCheckAvailabilityTool(catalogService *catalog.CatalogService) *CheckAvailabilityTool {
	return &CheckAvailabilityTool{catalogService: catalogService}
}

func (t *CheckAvailabilityTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "check_availability",
		Description: "Check whether a room type is available for the requested dates.",
		Parameters:  json.RawMessage(checkAvailabilitySchema),
	}
}

func (t *CheckAvailabilityTool) Execute(ctx context.Context, _ users.User, raw json.RawMessage) (Result, error) {
	var args checkAvailabilityArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}
	args.RoomID = strings.TrimSpace(args.RoomID)
	if args.RoomID == "" {
		return Result{}, fmt.Errorf("%w: room_id is required", chats.ErrInvalidArgs)
	}

	checkIn, err := time.Parse(isoDateLayout, args.CheckIn)
	if err != nil {
		return Result{}, fmt.Errorf("%w: check_in must be YYYY-MM-DD", chats.ErrInvalidArgs)
	}
	checkOut, err := time.Parse(isoDateLayout, args.CheckOut)
	if err != nil {
		return Result{}, fmt.Errorf("%w: check_out must be YYYY-MM-DD", chats.ErrInvalidArgs)
	}
	if !checkOut.After(checkIn) {
		return Result{}, fmt.Errorf("%w: check_out must be after check_in", chats.ErrInvalidArgs)
	}

	available, err := t.catalogService.IsRoomAvailable(ctx, args.RoomID, timec.Date{Value: checkIn}, timec.Date{Value: checkOut})
	if err != nil {
		return Result{}, err
	}

	response := availabilityResult{
		RoomID:    args.RoomID,
		CheckIn:   args.CheckIn,
		CheckOut:  args.CheckOut,
		Available: available,
	}
	uiData, err := json.Marshal(response)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Content: response,
		UI:      &chats.UI{Type: chats.UIAvailability, Data: uiData},
	}, nil
}
