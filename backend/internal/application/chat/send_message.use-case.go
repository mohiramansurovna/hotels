package chat

import (
	"context"
	"strings"
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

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
	txRunner  ports.TxRunner
}

func NewSendMessageUseCase(chatsRepo chats.IRepository, usersRepo users.IRepository, llm ports.LLMClient, txRunner ports.TxRunner) *SendMessageUseCase {
	return &SendMessageUseCase{chatsRepo: chatsRepo, usersRepo: usersRepo, llm: llm, txRunner: txRunner}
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
		if session.UserID != user.ID {
			return SendMessageOutput{}, chats.ErrSessionNotFound
		}
		history, err = uc.chatsRepo.ListMessagesBySessionID(ctx, session.ID)
		if err != nil {
			return SendMessageOutput{}, err
		}
	}

	userMessage := chats.Message{Role: chats.RoleUser, Content: in.Text}

	resp, err := uc.llm.Chat(ctx, buildSystemPrompt(time.Now(), existingUser), toLLMMessages(append(history, userMessage)))
	if err != nil {
		return SendMessageOutput{}, err
	}
	if strings.TrimSpace(resp.Text) == "" {
		return SendMessageOutput{}, chats.ErrEmptyReply
	}
	reply := chats.Message{Role: chats.RoleAssistant, Content: resp.Text}

	return ports.Execute(ctx, uc.txRunner, func(txCtx context.Context) (SendMessageOutput, error) {
		if isNew {
			session, err = uc.chatsRepo.CreateSession(txCtx, chats.Session{UserID: existingUser.ID})
			if err != nil {
				return SendMessageOutput{}, err
			}
		}

		userMessage.SessionID = session.ID
		if _, err := uc.chatsRepo.AppendMessage(txCtx, userMessage); err != nil {
			return SendMessageOutput{}, err
		}

		reply.SessionID = session.ID
		if _, err := uc.chatsRepo.AppendMessage(txCtx, reply); err != nil {
			return SendMessageOutput{}, err
		}

		return SendMessageOutput{SessionID: session.ID, Reply: reply.Content}, nil
	})
}

func toLLMMessages(msgs []chats.Message) []ports.LLMMessage {
	out := make([]ports.LLMMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, ports.LLMMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCalls:  m.ToolCalls,
			ToolCallID: m.ToolCallID,
		})
	}
	return out
}
