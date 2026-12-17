package tools

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/core/orders"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type Registry struct {
	tools map[string]Tool
	order []string
}

var _ ports.IToolRegistry = (*Registry)(nil)

func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{
		tools: make(map[string]Tool, len(tools)),
		order: make([]string, 0, len(tools)),
	}
	for _, t := range tools {
		name := t.Definition().Name
		if _, exists := r.tools[name]; exists {
			panic("duplicate tool name: " + name)
		}
		r.tools[name] = t
		r.order = append(r.order, name)
	}
	return r
}

func (r *Registry) Definitions() []ports.ToolDefinition {
	defs := make([]ports.ToolDefinition, 0, len(r.order))
	for _, name := range r.order {
		defs = append(defs, r.tools[name].Definition())
	}
	return defs
}
func (r *Registry) Execute(ctx context.Context, user users.User, call chats.ToolCall) ports.ToolOutput {
	tool, ok := r.tools[call.Name]
	if !ok {
		return toolError("NOT_FOUND", "unknown tool "+call.Name)
	}

	res, err := tool.Execute(ctx, user, call.Args)
	if err != nil {
		return toolDomainError(call.Name, err)
	}

	content, err := json.Marshal(res.Content)
	if err != nil {
		return toolDomainError(call.Name, err)
	}
	return ports.ToolOutput{Content: string(content), UI: res.UI}
}

func toolDomainError(toolName string, err error) ports.ToolOutput {
	switch {
	case errors.Is(err, chats.ErrInvalidArgs),
		errors.Is(err, orders.ErrInvalidAmount):
		return toolError("VALIDATION", err.Error())
	case errors.Is(err, bookings.ErrNotCancellable):
		return toolError("CONFLICT", err.Error())
	case errors.Is(err, bookings.ErrInvalidDates),
		errors.Is(err, bookings.ErrInvalidQuantity),
		errors.Is(err, bookings.ErrInvalidGuests),
		errors.Is(err, bookings.ErrCapacityExceeded),
		errors.Is(err, bookings.ErrEmptyBooking):
		return toolError("VALIDATION", err.Error())
	case errors.Is(err, rooms.ErrNotFound),
		errors.Is(err, hotels.ErrNotFound),
		errors.Is(err, bookings.ErrNotFound),
		errors.Is(err, users.ErrUserNotFound):
		return toolError("NOT_FOUND", err.Error())
	case errors.Is(err, orders.ErrInvalidUser):
		return toolError("FORBIDDEN", err.Error())
	case errors.Is(err, rooms.ErrNotAvailable):
		return toolError("NOT_AVAILABLE", err.Error())
	default:
		slog.Error("tool call failed", "tool", toolName, "err", err)
		return toolError("INTERNAL", "internal error")
	}
}

func toolError(code, message string) ports.ToolOutput {
	b, _ := json.Marshal(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
	return ports.ToolOutput{Content: string(b)}
}
