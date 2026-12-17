package dtos

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/chat"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
)

type SendChatMessageDTO struct {
	SessionID string `json:"session_id" validate:"omitempty,uuid"`
	Text      string `json:"text" validate:"required"`
}

func (dto SendChatMessageDTO) ToInput() (chat.SendMessageInput, error) {
	dto.Text = strings.TrimSpace(dto.Text)
	if err := validateStruct(dto); err != nil {
		return chat.SendMessageInput{}, err
	}

	return chat.SendMessageInput{
		SessionID: dto.SessionID,
		Text:      dto.Text,
	}, nil
}

type SendChatMessageResponseDTO struct {
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
}

type ChatSessionDTO struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ChatSessionsFromDomain(sessions []chats.Session) []ChatSessionDTO {
	result := make([]ChatSessionDTO, 0, len(sessions))
	for _, session := range sessions {
		result = append(result, ChatSessionDTO{
			ID:        session.ID,
			Title:     session.Title,
			CreatedAt: session.CreatedAt,
			UpdatedAt: session.UpdatedAt,
		})
	}
	return result
}

type ChatSessionMessagesDTO struct {
	SessionID string           `json:"session_id"`
	Messages  []ChatMessageDTO `json:"messages"`
}

type ChatMessageDTO struct {
	Seq        int               `json:"seq"`
	Role       chats.Role        `json:"role"`
	Content    string            `json:"content"`
	ToolCalls  []ChatToolCallDTO `json:"tool_calls,omitempty"`
	ToolCallID string            `json:"tool_call_id,omitempty"`
	ToolName   string            `json:"tool_name,omitempty"`
	UI         *ChatUIDTO        `json:"ui,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
}

type ChatToolCallDTO struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type ChatUIDTO struct {
	Type chats.UIType    `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

func ChatSessionMessagesFromDomain(result chat.SessionWithMessages) ChatSessionMessagesDTO {
	messages := make([]ChatMessageDTO, 0, len(result.Messages))
	for _, message := range result.Messages {
		dto := ChatMessageDTO{
			Seq:        message.Seq,
			Role:       message.Role,
			Content:    message.Content,
			ToolCallID: message.ToolCallID,
			ToolName:   message.ToolName,
			CreatedAt:  message.CreatedAt,
		}
		if len(message.ToolCalls) > 0 {
			dto.ToolCalls = make([]ChatToolCallDTO, 0, len(message.ToolCalls))
			for _, toolCall := range message.ToolCalls {
				dto.ToolCalls = append(dto.ToolCalls, ChatToolCallDTO{
					ID:   toolCall.ID,
					Name: toolCall.Name,
					Args: toolCall.Args,
				})
			}
		}
		if message.UI.Type != "" {
			dto.UI = &ChatUIDTO{Type: message.UI.Type, Data: message.UI.Data}
		}
		messages = append(messages, dto)
	}

	return ChatSessionMessagesDTO{SessionID: result.SessionID, Messages: messages}
}
