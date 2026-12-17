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
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

const (
	isoDateLayout      = "2006-01-02"
	httpDateLayout     = "02-01-2006" // what SearchHotelsQueryDTO expects
	searchHotelsLimit  = 5
	searchHotelsSchema = `{
  "type": "object",
  "properties": {
    "city": {"type": "string", "description": "City name in English, e.g. Tashkent"},
    "check_in": {"type": "string", "description": "Check-in date, YYYY-MM-DD"},
    "check_out": {"type": "string", "description": "Check-out date, YYYY-MM-DD, after check_in"},
    "adults": {"type": "integer", "description": "Number of adults, at least 1"},
    "children": {"type": "integer", "description": "Number of children, 0 if none"},
    "max_price_per_night": {"type": "integer", "description": "Maximum price per night in UZS. Set only if the user gave a number"}
  },
  "required": ["city", "check_in", "check_out", "adults"]
}`
)

type hotelBrief struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Stars   int16       `json:"stars"`
	Address string      `json:"address"`
	Rooms   []roomBrief `json:"rooms"`
}

type roomBrief struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	CapacityAdults   int    `json:"capacity_adults"`
	CapacityChildren int    `json:"capacity_children"`
	PricePerNight    int64  `json:"price_per_night"`
	TotalPrice       int64  `json:"total_price"`
}

type searchHotelsArgs struct {
	City             string `json:"city"`
	CheckIn          string `json:"check_in"`
	CheckOut         string `json:"check_out"`
	Adults           int    `json:"adults"`
	Children         int    `json:"children"`
	MaxPricePerNight int64  `json:"max_price_per_night"`
}

type SearchHotelsTool struct {
	catalogService *catalog.CatalogService // ADAPT: your catalog service type
}

var _ Tool = (*SearchHotelsTool)(nil)

func NewSearchHotelsTool(catalogService *catalog.CatalogService) *SearchHotelsTool {
	return &SearchHotelsTool{catalogService: catalogService}
}

func (t *SearchHotelsTool) Definition() ports.ToolDefinition {
	return ports.ToolDefinition{
		Name:        "search_hotels",
		Description: "Search hotels that have rooms available for a city, dates and number of guests. Returns up to 5 hotels, each with the room types that fit the guests, price per night and total price for the whole stay in UZS.",
		Parameters:  json.RawMessage(searchHotelsSchema),
	}
}

func (t *SearchHotelsTool) Execute(ctx context.Context, _ users.User, raw json.RawMessage) (Result, error) {
	var args searchHotelsArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return Result{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	filters, err := buildSearchHotelsFilters(args, time.Now())
	if err != nil {
		return Result{}, err
	}

	found, err := t.catalogService.Search(ctx, filters)
	if err != nil {
		return Result{}, err
	}

	response := presenters.PresentSearchHotelResultWithPagination(found) // ADAPT: returns SearchResultWithPaginationResponse

	briefs := make([]hotelBrief, 0, len(response.Items))
	for _, h := range response.Items {
		rooms := make([]roomBrief, 0, len(h.Rooms))
		for _, r := range h.Rooms {
			rooms = append(rooms, roomBrief{
				ID:               r.ID,
				Name:             r.Name,
				CapacityAdults:   r.CapacityAdults,
				CapacityChildren: r.CapacityChildren,
				PricePerNight:    r.PricePerNight,
				TotalPrice:       r.TotalPrice,
			})
		}
		briefs = append(briefs, hotelBrief{
			ID:      h.ID,
			Name:    h.Name,
			Stars:   h.Stars,
			Address: h.Address,
			Rooms:   rooms,
		})
	}

	result := Result{
		Content: map[string]any{
			"hotels":        briefs,
			"total_results": response.TotalResults,
		},
	}

	if len(response.Items) > 0 {
		uiData, err := json.Marshal(response)
		if err != nil {
			return Result{}, err
		}
		result.UI = &chats.UI{Type: chats.UIHotelList, Data: uiData}
	}
	return result, nil
}

func buildSearchHotelsFilters(args searchHotelsArgs, now time.Time) (hotels.SearchFilters, error) {
	args.City = strings.TrimSpace(args.City)
	if args.City == "" {
		return hotels.SearchFilters{}, fmt.Errorf("%w: city is required", chats.ErrInvalidArgs)
	}
	if args.Adults < 1 {
		return hotels.SearchFilters{}, fmt.Errorf("%w: adults must be at least 1", chats.ErrInvalidArgs)
	}

	checkIn, err := time.Parse(isoDateLayout, args.CheckIn)
	if err != nil {
		return hotels.SearchFilters{}, fmt.Errorf("%w: check_in must be YYYY-MM-DD", chats.ErrInvalidArgs)
	}
	checkOut, err := time.Parse(isoDateLayout, args.CheckOut)
	if err != nil {
		return hotels.SearchFilters{}, fmt.Errorf("%w: check_out must be YYYY-MM-DD", chats.ErrInvalidArgs)
	}

	query := dtos.SearchHotelsQueryDTO{
		City:             args.City,
		CheckIn:          checkIn.Format(httpDateLayout),
		CheckOut:         checkOut.Format(httpDateLayout),
		Adults:           args.Adults,
		Children:         args.Children,
		MaxPricePerNight: args.MaxPricePerNight,
		Page:             1,
		Limit:            searchHotelsLimit,
	}

	filters, err := query.ToFilters()
	if err != nil {
		return hotels.SearchFilters{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}
	if err := filters.Validate(); err != nil {
		return hotels.SearchFilters{}, fmt.Errorf("%w: %s", chats.ErrInvalidArgs, err)
	}

	// UTC is behind Tashkent, so this never rejects a date that is valid locally.
	if today := now.UTC().Truncate(24 * time.Hour); checkIn.Before(today) {
		return hotels.SearchFilters{}, fmt.Errorf("%w: check_in is in the past", chats.ErrInvalidArgs)
	}

	return filters, nil
}
