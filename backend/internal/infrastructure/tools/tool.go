package tools

import (
	"context"
	"encoding/json"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type Result struct {
	Content any // compact, marshaled into the tool message
	UI      *chats.UI
}

type Tool interface {
	Definition() ports.ToolDefinition
	Execute(ctx context.Context, user users.User, args json.RawMessage) (Result, error)
}
