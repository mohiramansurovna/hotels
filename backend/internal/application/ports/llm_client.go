package ports

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
)

type LLMMessage struct {
	Role       chats.Role
	Content    string
	ToolCalls  []chats.ToolCall // assistant
	ToolCallID string           // tool
	ToolName   string
}

type LLMResponse struct {
	Text      string
	ToolCalls []chats.ToolCall
}

type LLMClient interface {
	Chat(ctx context.Context, system string, msgs []LLMMessage) (LLMResponse, error)
}
