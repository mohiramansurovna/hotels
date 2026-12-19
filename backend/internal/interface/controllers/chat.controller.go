package controllers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/chat"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/middleware"
)

type ChatController struct {
	sendMessageUseCase *chat.SendMessageUseCase
	chatsService       *chat.ChatsService
	auth               func(http.HandlerFunc) http.HandlerFunc
}

func NewChatController(sendMessageUseCase *chat.SendMessageUseCase, chatsService *chat.ChatsService, auth func(http.HandlerFunc) http.HandlerFunc) *ChatController {
	return &ChatController{sendMessageUseCase: sendMessageUseCase, chatsService: chatsService, auth: auth}
}

func (c *ChatController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /chat/messages", c.auth(c.sendMessage))
	mux.HandleFunc("GET /chat/sessions", c.auth(c.listSessions))
	mux.HandleFunc("GET /chat/sessions/{sessionID}", c.auth(c.findSession))
}

func (c *ChatController) listSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := c.chatsService.ListSessions(r.Context(), middleware.Sub(r.Context()))
	if err != nil {
		writeChatError(w, err)
		return
	}

	httputils.WriteJson(w, http.StatusOK, dtos.ChatSessionsFromDomain(sessions))
}

func (c *ChatController) findSession(w http.ResponseWriter, r *http.Request) {
	result, err := c.chatsService.FindSession(
		r.Context(),
		middleware.Sub(r.Context()),
		r.PathValue("sessionID"),
	)
	if err != nil {
		writeChatError(w, err)
		return
	}

	httputils.WriteJson(w, http.StatusOK, dtos.ChatSessionMessagesFromDomain(result))
}

func (c *ChatController) sendMessage(w http.ResponseWriter, r *http.Request) {
	var req dtos.SendChatMessageDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	input, err := req.ToInput()
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	result, err := c.sendMessageUseCase.Execute(r.Context(), users.User{
		CognitoSub: middleware.Sub(r.Context()),
	}, input)
	if err != nil {
		writeChatError(w, err)
		return
	}

	httputils.WriteJson(w, http.StatusOK, dtos.SendChatMessageResponseDTO{
		SessionID: result.SessionID,
		Reply:     result.Reply,
	})
}

func writeChatError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, chats.ErrSessionNotFound):
		httputils.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, users.ErrUserNotFound):
		httputils.WriteError(w, http.StatusForbidden, "Complete your account profile before using chat.")
	case errors.Is(err, chats.ErrEmptyReply), errors.Is(err, chats.ErrToolCallLimit):
		slog.Error("chat request failed", "err", err)
		httputils.WriteError(w, http.StatusBadGateway, "chat service could not complete the request")
	default:
		slog.Error("chat request failed", "err", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
