package ports

import (
	"context"
	"encoding/json"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type ToolDefinition struct {
	Name        string
	Description string
	Parameters  json.RawMessage // JSON Schema, hand-written per tool
}

type ToolOutput struct {
	Content string    // JSON string stored in the tool message, seen by the LLM
	UI      *chats.UI // stored in ui, seen only by the frontend
}

type IToolRegistry interface {
	Definitions() []ToolDefinition
	// Never returns an error: failures become {"error":{code,message}} in Content,
	// because the model has to see them.
	Execute(ctx context.Context, user users.User, call chats.ToolCall) ToolOutput
}
