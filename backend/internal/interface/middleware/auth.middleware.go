package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/mohiramansurovna/hotels/backend/internal/application/identity"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
)

type ctxKey string

const (
	subKey   ctxKey = "sub"
	tokenKey ctxKey = "token"
)

func Auth(provider identity.IdentityProvider) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				unauthorized(w)
				return
			}

			sub, err := provider.VerifyToken(r.Context(), token)
			if err != nil {
				unauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), subKey, sub)
			ctx = context.WithValue(ctx, tokenKey, token)
			next(w, r.WithContext(ctx))
		}
	}
}

func Sub(ctx context.Context) string {
	sub, _ := ctx.Value(subKey).(string)
	return sub
}

func Token(ctx context.Context) string {
	token, _ := ctx.Value(tokenKey).(string)
	return token
}

func unauthorized(w http.ResponseWriter) {
	httputils.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
}
