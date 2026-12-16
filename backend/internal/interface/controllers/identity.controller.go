package controllers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/identity"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/middleware"
)

type IdentityController struct {
	service *identity.Service
	auth    func(http.HandlerFunc) http.HandlerFunc
}

func NewIdentityController(service *identity.Service, auth func(http.HandlerFunc) http.HandlerFunc) *IdentityController {
	return &IdentityController{service: service, auth: auth}
}

func (mc *IdentityController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /me", mc.auth(mc.get))
	mux.HandleFunc("PUT /me", mc.auth(mc.save))
}

type profileRequest struct {
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
}

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
}

func (mc *IdentityController) get(w http.ResponseWriter, r *http.Request) {
	user, err := mc.service.Get(r.Context(), middleware.Sub(r.Context()))
	writeUser(w, user, err)
}

func (mc *IdentityController) save(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		req.FirstName == "" || req.LastName == "" || req.PhoneNumber == "" {
		httputils.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	ctx := r.Context()
	user, err := mc.service.Save(ctx, middleware.Sub(ctx), middleware.Token(ctx), identity.Profile(req))
	writeUser(w, user, err)
}

func writeUser(w http.ResponseWriter, u users.User, err error) {
	if errors.Is(err, users.ErrUserNotFound) {
		httputils.WriteJson(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("me: %v", err)
		httputils.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	httputils.WriteJson(w, http.StatusOK, userResponse{
		ID:          u.ID,
		Email:       u.Email,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		PhoneNumber: u.PhoneNumber,
	})
}
