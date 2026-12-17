package chat

import (
	"context"
	"strings"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

const maxToolCallsPerTurn = 8

type SendMessageInput struct {
	SessionID string // empty -> new session
	Text      string
}

type SendMessageOutput struct {
	SessionID string
	Reply     string
}

type SendMessageUseCase struct {
	chatsRepo chats.IRepository
	usersRepo users.IRepository
	llm       ports.LLMClient
	tools     ports.IToolRegistry
	txRunner  ports.TxRunner
}

func NewSendMessageUseCase(chatsRepo chats.IRepository, usersRepo users.IRepository, llm ports.LLMClient, tools ports.IToolRegistry, txRunner ports.TxRunner) *SendMessageUseCase {
	return &SendMessageUseCase{chatsRepo: chatsRepo, usersRepo: usersRepo, llm: llm, tools: tools, txRunner: txRunner}
}

func (uc *SendMessageUseCase) Execute(ctx context.Context, user users.User, in SendMessageInput) (SendMessageOutput, error) {
	existingUser, err := uc.usersRepo.FindByCognitoSub(ctx, user.CognitoSub)
	if err != nil {
		return SendMessageOutput{}, err
	}

	var session chats.Session
	var history []chats.Message
	isNew := in.SessionID == ""

	if !isNew {
		session, err = uc.chatsRepo.FindSessionByID(ctx, in.SessionID)
		if err != nil {
			return SendMessageOutput{}, err
		}
		if session.UserID != existingUser.ID {
			return SendMessageOutput{}, chats.ErrSessionNotFound
		}
		history, err = uc.chatsRepo.ListMessagesBySessionID(ctx, session.ID)
		if err != nil {
			return SendMessageOutput{}, err
		}
	}

	userMessage := chats.Message{Role: chats.RoleUser, Content: in.Text}
	conversation := append(append([]chats.Message(nil), history...), userMessage)
	pendingMessages := []chats.Message{userMessage}
	systemPrompt := buildSystemPrompt(time.Now(), existingUser)
	var reply chats.Message
	toolCallCount := 0

	persistPendingMessages := func() error {
		if len(pendingMessages) == 0 {
			return nil
		}

		persistSession := session
		_, err := ports.Execute(ctx, uc.txRunner, func(txCtx context.Context) (struct{}, error) {
			if isNew {
				var err error
				persistSession, err = uc.chatsRepo.CreateSession(txCtx, chats.Session{UserID: existingUser.ID})
				if err != nil {
					return struct{}{}, err
				}
			}

			for _, message := range pendingMessages {
				message.SessionID = persistSession.ID
				if _, err := uc.chatsRepo.AppendMessage(txCtx, message); err != nil {
					return struct{}{}, err
				}
			}
			return struct{}{}, nil
		})
		if err != nil {
			return err
		}

		session = persistSession
		isNew = false
		pendingMessages = nil
		return nil
	}

	for {
		resp, err := uc.llm.Chat(ctx, systemPrompt, toLLMMessages(conversation))
		if err != nil {
			return SendMessageOutput{}, err
		}

		if len(resp.ToolCalls) == 0 {
			if strings.TrimSpace(resp.Text) == "" {
				return SendMessageOutput{}, chats.ErrEmptyReply
			}
			reply = chats.Message{Role: chats.RoleAssistant, Content: resp.Text}
			pendingMessages = append(pendingMessages, reply)
			if err := persistPendingMessages(); err != nil {
				return SendMessageOutput{}, err
			}
			break
		}
		if toolCallCount+len(resp.ToolCalls) > maxToolCallsPerTurn {
			return SendMessageOutput{}, chats.ErrToolCallLimit
		}
		if uc.tools == nil {
			return SendMessageOutput{}, chats.ErrToolRegistryUnavailable
		}
		toolCallCount += len(resp.ToolCalls)

		assistantMessage := chats.Message{
			Role:      chats.RoleAssistant,
			Content:   resp.Text,
			ToolCalls: resp.ToolCalls,
		}
		conversation = append(conversation, assistantMessage)
		pendingMessages = append(pendingMessages, assistantMessage)
		if err := persistPendingMessages(); err != nil {
			return SendMessageOutput{}, err
		}

		for _, call := range resp.ToolCalls {
			output := uc.tools.Execute(ctx, existingUser, call)
			toolMessage := chats.Message{
				Role:       chats.RoleTool,
				Content:    output.Content,
				ToolCallID: call.ID,
				ToolName:   call.Name,
			}
			if output.UI != nil {
				toolMessage.UI = *output.UI
			}
			conversation = append(conversation, toolMessage)
			pendingMessages = append(pendingMessages, toolMessage)
			if err := persistPendingMessages(); err != nil {
				return SendMessageOutput{}, err
			}
		}
	}

	return SendMessageOutput{SessionID: session.ID, Reply: reply.Content}, nil
}

func toLLMMessages(msgs []chats.Message) []ports.LLMMessage {
	out := make([]ports.LLMMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, ports.LLMMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCalls:  m.ToolCalls,
			ToolCallID: m.ToolCallID,
			ToolName:   m.ToolName,
		})
	}
	return out
}
