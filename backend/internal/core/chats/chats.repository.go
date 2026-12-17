package chats

import "context"

type IRepository interface {
	CreateSession(ctx context.Context, s Session) (Session, error)
	ListSessionsByUserID(ctx context.Context, userID string) ([]Session, error)
	FindSessionByID(ctx context.Context, sessionID string) (Session, error)
	AppendMessage(ctx context.Context, m Message) (Message, error)
	ListMessagesBySessionID(ctx context.Context, sessionID string) ([]Message, error)
}
