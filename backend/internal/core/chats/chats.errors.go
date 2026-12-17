package chats

import "errors"

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrEmptyReply      = errors.New("llm returned empty reply")
	ErrInvalidArgs     = errors.New("invalid tool call arguments")
)
