package chats

import (
	"time"
)

type Session struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	UpdatedAt time.Time
	Title     string
}

func NewSession(userID string, now time.Time) Session {
	return Session{UserID: userID, CreatedAt: now}
}
