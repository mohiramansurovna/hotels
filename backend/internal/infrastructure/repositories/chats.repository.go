package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
)

type ChatsRepository struct {
	pool *pgxpool.Pool
}

var _ chats.IRepository = (*ChatsRepository)(nil)

func NewChatsRepository(pool *pgxpool.Pool) *ChatsRepository {
	return &ChatsRepository{pool: pool}
}

func (r *ChatsRepository) CreateSession(ctx context.Context, s chats.Session) (chats.Session, error) {
	var id pgtype.UUID
	var createdAt pgtype.Timestamptz
	err := db.Conn(ctx, r.pool).QueryRow(ctx, `
		INSERT INTO chat_sessions (user_id)
		VALUES ($1)
		RETURNING id, created_at
	`, s.UserID).Scan(&id, &createdAt)
	if err != nil {
		return chats.Session{}, fmt.Errorf("create chat session: %w", err)
	}

	s.ID = id.String()
	s.CreatedAt = createdAt.Time
	return s, nil
}

func (r *ChatsRepository) ListSessionsByUserID(ctx context.Context, userID string) ([]chats.Session, error) {
	rows, err := db.Conn(ctx, r.pool).Query(ctx, `
		SELECT s.id, s.user_id, s.created_at,
			COALESCE(first_user_message.content, '') AS title,
			COALESCE(latest_message.created_at, s.created_at) AS updated_at
		FROM chat_sessions s
		LEFT JOIN LATERAL (
			SELECT content
			FROM chat_messages
			WHERE session_id = s.id AND role = 'user'
			ORDER BY seq
			LIMIT 1
		) first_user_message ON true
		LEFT JOIN LATERAL (
			SELECT created_at
			FROM chat_messages
			WHERE session_id = s.id
			ORDER BY seq DESC
			LIMIT 1
		) latest_message ON true
		WHERE s.user_id = $1
		ORDER BY updated_at DESC, s.id DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list chat sessions: %w", err)
	}

	sessionRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[chatSessionListRow])
	if err != nil {
		return nil, fmt.Errorf("collect chat sessions: %w", err)
	}

	sessions := make([]chats.Session, 0, len(sessionRows))
	for _, row := range sessionRows {
		sessions = append(sessions, chats.Session{
			ID:        row.ID.String(),
			UserID:    row.UserID.String(),
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
			Title:     row.Title,
		})
	}
	return sessions, nil
}

func (r *ChatsRepository) FindSessionByID(ctx context.Context, sessionID string) (chats.Session, error) {
	var row chatSessionRow
	err := db.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, user_id, created_at
		FROM chat_sessions
		WHERE id = $1
	`, sessionID).Scan(&row.ID, &row.UserID, &row.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return chats.Session{}, chats.ErrSessionNotFound
	}
	if err != nil {
		return chats.Session{}, fmt.Errorf("find chat session: %w", err)
	}

	return chats.Session{
		ID:        row.ID.String(),
		UserID:    row.UserID.String(),
		CreatedAt: row.CreatedAt.Time,
	}, nil
}

func (r *ChatsRepository) AppendMessage(ctx context.Context, m chats.Message) (chats.Message, error) {
	var toolCalls any
	if len(m.ToolCalls) > 0 {
		data, err := json.Marshal(m.ToolCalls)
		if err != nil {
			return chats.Message{}, fmt.Errorf("marshal chat tool calls: %w", err)
		}
		toolCalls = string(data)
	}

	var ui any
	if m.UI.Type != "" {
		data, err := json.Marshal(m.UI)
		if err != nil {
			return chats.Message{}, fmt.Errorf("marshal chat UI: %w", err)
		}
		ui = string(data)
	}

	var toolCallID any
	if m.ToolCallID != "" {
		toolCallID = m.ToolCallID
	}
	var toolName any
	if m.ToolName != "" {
		toolName = m.ToolName
	}

	var seq int64
	var createdAt pgtype.Timestamptz
	err := db.Conn(ctx, r.pool).QueryRow(ctx, `
		INSERT INTO chat_messages
			(session_id, role, content, tool_calls, tool_call_id, tool_name, ui)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING seq, created_at
	`, m.SessionID, string(m.Role), m.Content, toolCalls, toolCallID, toolName, ui,
	).Scan(&seq, &createdAt)
	if err != nil {
		return chats.Message{}, fmt.Errorf("append chat message: %w", err)
	}

	m.Seq = int(seq)
	m.CreatedAt = createdAt.Time
	return m, nil
}

func (r *ChatsRepository) ListMessagesBySessionID(ctx context.Context, sessionID string) ([]chats.Message, error) {
	rows, err := db.Conn(ctx, r.pool).Query(ctx, `
		SELECT seq, session_id, role, content, tool_calls,
			tool_call_id, tool_name, ui, created_at
		FROM chat_messages
		WHERE session_id = $1
		ORDER BY seq
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list chat messages: %w", err)
	}

	messageRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[chatMessageRow])
	if err != nil {
		return nil, fmt.Errorf("collect chat messages: %w", err)
	}

	messages := make([]chats.Message, 0, len(messageRows))
	for _, row := range messageRows {
		message, err := toChatMessageDomain(row)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, nil
}

type chatSessionRow struct {
	ID        pgtype.UUID        `db:"id"`
	UserID    pgtype.UUID        `db:"user_id"`
	CreatedAt pgtype.Timestamptz `db:"created_at"`
}

type chatSessionListRow struct {
	ID        pgtype.UUID        `db:"id"`
	UserID    pgtype.UUID        `db:"user_id"`
	CreatedAt pgtype.Timestamptz `db:"created_at"`
	UpdatedAt pgtype.Timestamptz `db:"updated_at"`
	Title     string             `db:"title"`
}

type chatMessageRow struct {
	Seq        int64              `db:"seq"`
	SessionID  pgtype.UUID        `db:"session_id"`
	Role       string             `db:"role"`
	Content    string             `db:"content"`
	ToolCalls  []byte             `db:"tool_calls"`
	ToolCallID *string            `db:"tool_call_id"`
	ToolName   *string            `db:"tool_name"`
	UI         []byte             `db:"ui"`
	CreatedAt  pgtype.Timestamptz `db:"created_at"`
}

func toChatMessageDomain(row chatMessageRow) (chats.Message, error) {
	message := chats.Message{
		Seq:       int(row.Seq),
		SessionID: row.SessionID.String(),
		Role:      chats.Role(row.Role),
		Content:   row.Content,
		CreatedAt: row.CreatedAt.Time,
	}
	if row.ToolCallID != nil {
		message.ToolCallID = *row.ToolCallID
	}
	if row.ToolName != nil {
		message.ToolName = *row.ToolName
	}
	if len(row.ToolCalls) > 0 {
		if err := json.Unmarshal(row.ToolCalls, &message.ToolCalls); err != nil {
			return chats.Message{}, fmt.Errorf("unmarshal chat tool calls for message %d: %w", row.Seq, err)
		}
	}
	if len(row.UI) > 0 {
		if err := json.Unmarshal(row.UI, &message.UI); err != nil {
			return chats.Message{}, fmt.Errorf("unmarshal chat UI for message %d: %w", row.Seq, err)
		}
	}
	return message, nil
}
