package chats

import (
	"encoding/json"
	"time"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type ToolCall struct {
	ID               string
	Name             string
	Args             json.RawMessage
	ThoughtSignature []byte
}

type UIType string

const (
	UIHotelList    UIType = "hotel_list"
	UIHotelDetails UIType = "hotel_details"
	UIAvailability UIType = "availability"
	UIBooking      UIType = "booking"
	UIBookingList  UIType = "booking_list"
	UIOrder        UIType = "order"
	// UIConfirmation UIType = "confirmation"  // added with pending actions
)

type UI struct {
	Type UIType
	Data json.RawMessage
}

type Message struct {
	Seq        int
	SessionID  string
	Role       Role
	Content    string
	ToolCalls  []ToolCall
	ToolCallID string
	ToolName   string
	UI         UI
	CreatedAt  time.Time
}
