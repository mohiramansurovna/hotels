package chats

import "errors"

var (
	ErrSessionNotFound         = errors.New("session not found")
	ErrEmptyReply              = errors.New("llm returned empty reply")
	ErrInvalidArgs             = errors.New("invalid tool call arguments")
	ErrToolCallLimit           = errors.New("llm exceeded the tool call limit")
	ErrToolRegistryUnavailable = errors.New("tool registry is not configured")
)
