package chat

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type SessionWithMessages struct {
	SessionID string
	Messages  []chats.Message
}

type ChatsService struct {
	chatsRepo chats.IRepository
	usersRepo users.IRepository
}

func NewChatsService(chatsRepo chats.IRepository, usersRepo users.IRepository) *ChatsService {
	return &ChatsService{chatsRepo: chatsRepo, usersRepo: usersRepo}
}

func (s *ChatsService) ListSessions(ctx context.Context, cognitoSub string) ([]chats.Session, error) {
	user, err := s.usersRepo.FindByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return nil, err
	}
	return s.chatsRepo.ListSessionsByUserID(ctx, user.ID)
}

func (s *ChatsService) FindSession(ctx context.Context, cognitoSub, sessionID string) (SessionWithMessages, error) {
	user, err := s.usersRepo.FindByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return SessionWithMessages{}, err
	}

	session, err := s.chatsRepo.FindSessionByID(ctx, sessionID)
	if err != nil {
		return SessionWithMessages{}, err
	}
	if session.UserID != user.ID {
		return SessionWithMessages{}, chats.ErrSessionNotFound
	}

	messages, err := s.chatsRepo.ListMessagesBySessionID(ctx, session.ID)
	if err != nil {
		return SessionWithMessages{}, err
	}
	return SessionWithMessages{
		SessionID: session.ID,
		Messages:  messages,
	}, nil
}
