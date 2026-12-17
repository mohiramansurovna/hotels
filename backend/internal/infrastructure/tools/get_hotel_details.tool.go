package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mohiramansurovna/hotels/backend/internal/application/catalog"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

const getHotelDetailsSchema = `{
  "type": "object",
  "properties": {
    "hotel_id": {"type": "string", "description": "ID of the hotel to retrieve"}
  },
  "required": ["hotel_id"]
}`

type getHotelDetailsArgs struct {
	HotelID string `json:"hotel_id"`
}

type hotelDetails struct {
	ID           string                    `json:"id"`
	Name         string                    `json:"name"`
	City         string                    `json:"city"`
	Address      string                    `json:"address"`
	Stars        int16                     `json:"stars"`
	Description  string                    `json:"description"`
	Amenities    []string                  `json:"amenities"`
	Photos       []string                  `json:"photos"`
	CheckInTime  string                    `json:"check_in_time"`
	CheckOutTime string                    `json:"check_out_time"`
	Rooms        []presenters.RoomResponse `json:"rooms"`
}

type GetHotelDetailsTool struct {
	catalogService *catalog.CatalogService
}

var _ Tool = (*GetHotelDetailsTool)(nil)

func NewGetHotelDetailsTool(catalogService *catalog.CatalogService) *GetHotelDetailsTool {
	return &GetHotelDetailsTool{catalogService: catalogService}
}

func (t *GetHotelDetailsTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "get_hotel_details",
		Description: "Get a hotel's full details, including its description, amenities, photos, check-in/out times, and room types.",
		Parameters:  json.RawMessage(getHotelDetailsSchema),
	}
}

func (t *GetHotelDetailsTool) Execute(ctx context.Context, _ users.User, raw json.RawMessage) (Result, error) {
	var args getHotelDetailsArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}
	args.HotelID = strings.TrimSpace(args.HotelID)
	if args.HotelID == "" {
		return Result{}, fmt.Errorf("%w: hotel_id is required", chats.ErrInvalidArgs)
	}

	hotel, hotelRooms, err := t.catalogService.FindById(ctx, args.HotelID)
	if err != nil {
		return Result{}, err
	}

	details := hotelDetails{
		ID:           hotel.ID,
		Name:         hotel.Name,
		City:         hotel.City,
		Address:      hotel.Address,
		Stars:        hotel.Stars,
		Description:  hotel.Description,
		Amenities:    hotel.Amenities,
		Photos:       hotel.Photos,
		CheckInTime:  presenters.HourMinutePresenter(hotel.CheckInTime),
		CheckOutTime: presenters.HourMinutePresenter(hotel.CheckOutTime),
		Rooms:        make([]presenters.RoomResponse, 0, len(hotelRooms)),
	}
	for _, room := range hotelRooms {
		details.Rooms = append(details.Rooms, presenters.PresentRoom(room))
	}

	uiData, err := json.Marshal(details)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Content: map[string]any{"hotel": details},
		UI:      &chats.UI{Type: chats.UIHotelDetails, Data: uiData},
	}, nil
}
